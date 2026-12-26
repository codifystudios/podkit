package compose

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"net/netip"
	"os"
	"slices"

	"github.com/codifystudios/podkit/api/types/network"
	"github.com/codifystudios/podkit/api/types/secret"
	"github.com/codifystudios/podkit/api/types/volume"
	"github.com/codifystudios/podkit/compose/types"
	"go.yaml.in/yaml/v3"
)

func digest(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err) // Only plain data is hashed.
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// definition hashes a network or volume by the settings that are present, so
// that later versions of the model do not change it.
func definition(v any) (string, error) {
	data, err := yaml.Marshal(v)
	if err != nil {
		return "", err
	}
	return digest(data), nil
}

// objectName is the Podman name of a network, volume or secret.
func objectName(project, key, name string, external types.Bool) string {
	switch {
	case name != "":
		return name
	case bool(external):
		return key
	}
	return project + "_" + key
}

// owned fails if an existing object belongs to someone else or was created
// from another definition.
func owned(kind, name, project, hash string, labels map[string]string) error {
	switch {
	case labels[LabelProject] != project:
		return fmt.Errorf("%s %s exists and is not part of project %s; declare it external", kind, name, project)
	case labels[LabelHash] != hash:
		return fmt.Errorf("the definition of %s %s changed; remove it first, Down keeps volumes unless asked", kind, name)
	}
	return nil
}

func (e *Engine) network(ctx context.Context, project, name string, n types.Network, report *Report) error {
	exists, err := e.cli.Networks().Exists(ctx, name)
	if err != nil {
		return err
	}
	if n.External {
		if !exists {
			return fmt.Errorf("external network %s does not exist", name)
		}
		return nil
	}

	hash, err := definition(n)
	if err != nil {
		return err
	}
	if exists {
		info, err := e.cli.Networks().Inspect(ctx, name)
		if err != nil {
			return err
		}
		return owned("network", name, project, hash, info.Labels)
	}

	labels := map[string]string{}
	maps.Copy(labels, n.Labels)
	labels[LabelProject], labels[LabelHash] = project, hash
	opts := network.CreateOptions{
		Name: name, Driver: n.Driver, Internal: bool(n.Internal), IPv6Enabled: bool(n.EnableIPv6),
		Options: n.DriverOpts, Labels: labels,
	}
	if n.IPAM.Driver != "" && n.IPAM.Driver != "default" {
		opts.IPAMOptions = map[string]string{"driver": n.IPAM.Driver}
	}
	for _, pool := range n.IPAM.Config {
		subnet := network.Subnet{Subnet: pool.Subnet, Gateway: pool.Gateway}
		if pool.IPRange != "" {
			if subnet.LeaseRange, err = leaseRange(pool.IPRange); err != nil {
				return fmt.Errorf("network %s: %w", name, err)
			}
		}
		opts.Subnets = append(opts.Subnets, subnet)
	}
	if _, err := e.cli.Networks().Create(ctx, opts); err != nil {
		return err
	}
	report.add("network", name, "created")
	return nil
}

// leaseRange turns a prefix into its first and last address.
func leaseRange(cidr string) (*network.LeaseRange, error) {
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil {
		return nil, err
	}
	first := prefix.Masked().Addr()
	bytes := first.AsSlice()
	for bit := prefix.Bits(); bit < len(bytes)*8; bit++ {
		bytes[bit/8] |= 1 << (7 - bit%8)
	}
	last, _ := netip.AddrFromSlice(bytes)
	return &network.LeaseRange{StartIP: first.String(), EndIP: last.String()}, nil
}

func (e *Engine) volume(ctx context.Context, project, name string, v types.Volume, report *Report) error {
	exists, err := e.cli.Volumes().Exists(ctx, name)
	if err != nil {
		return err
	}
	if v.External {
		if !exists {
			return fmt.Errorf("external volume %s does not exist", name)
		}
		return nil
	}

	hash, err := definition(v)
	if err != nil {
		return err
	}
	if exists {
		info, err := e.cli.Volumes().Inspect(ctx, name)
		if err != nil {
			return err
		}
		return owned("volume", name, project, hash, info.Labels)
	}

	labels := map[string]string{}
	maps.Copy(labels, v.Labels)
	labels[LabelProject], labels[LabelHash] = project, hash
	opts := volume.CreateOptions{Name: name, Driver: v.Driver, Options: v.DriverOpts, Labels: labels}
	if _, err := e.cli.Volumes().Create(ctx, opts); err != nil {
		return err
	}
	report.add("volume", name, "created")
	return nil
}

func secretValue(s types.Secret) ([]byte, error) {
	switch {
	case s.File != "":
		return os.ReadFile(s.File)
	case s.Environment != "":
		return []byte(s.Value), nil
	}
	return []byte(s.Content), nil
}

// secret creates or replaces a secret and returns the digest of its value.
// Containers keep the value they were created with.
func (e *Engine) secret(ctx context.Context, project, name string, s types.Secret, report *Report) (string, error) {
	exists, err := e.cli.Secrets().Exists(ctx, name)
	if err != nil {
		return "", err
	}
	if s.External {
		if !exists {
			return "", fmt.Errorf("external secret %s does not exist", name)
		}
		info, err := e.cli.Secrets().Inspect(ctx, name, secret.InspectOptions{})
		if err != nil {
			return "", err
		}
		return info.ID + info.UpdatedAt.String(), nil
	}

	value, err := secretValue(s)
	if err != nil {
		return "", fmt.Errorf("secret %s: %w", name, err)
	}
	hash := digest(struct {
		Value  []byte
		Labels map[string]string
	}{value, s.Labels})

	action := "created"
	if exists {
		info, err := e.cli.Secrets().Inspect(ctx, name, secret.InspectOptions{})
		if err != nil {
			return "", err
		}
		if info.Spec.Labels[LabelProject] != project {
			return "", fmt.Errorf("secret %s exists and is not part of project %s; declare it external", name, project)
		}
		if info.Spec.Labels[LabelHash] == hash {
			return hash, nil
		}
		action = "replaced"
	}

	labels := map[string]string{}
	maps.Copy(labels, s.Labels)
	labels[LabelProject], labels[LabelHash] = project, hash
	if _, err := e.cli.Secrets().Create(ctx, name, value, secret.CreateOptions{Labels: labels, Replace: exists}); err != nil {
		return "", err
	}
	report.add("secret", name, action)
	return hash, nil
}

// prepare creates what the selected services use and returns their Podman
// names and the digests of the secrets.
func (e *Engine) prepare(ctx context.Context, p *types.Project, services []string, report *Report) (names, map[string]string, error) {
	n := names{
		project: p, networks: map[string]string{}, volumes: map[string]string{},
		secrets: map[string]string{}, configs: map[string]string{},
	}
	digests := map[string]string{}

	for _, service := range services {
		s := p.Services[service]
		if s.NetworkMode == "" {
			keys := slices.Sorted(maps.Keys(s.Networks))
			if len(keys) == 0 {
				keys = []string{"default"}
			}
			for _, key := range keys {
				if n.networks[key] != "" {
					continue
				}
				def := p.Networks[key]
				n.networks[key] = objectName(p.Name, key, def.Name, def.External)
				if err := e.network(ctx, p.Name, n.networks[key], def, report); err != nil {
					return n, nil, err
				}
			}
		}
		for _, m := range s.Volumes {
			if m.Type != types.MountVolume || m.Source == "" || n.volumes[m.Source] != "" {
				continue
			}
			def := p.Volumes[m.Source]
			n.volumes[m.Source] = objectName(p.Name, m.Source, def.Name, def.External)
			if err := e.volume(ctx, p.Name, n.volumes[m.Source], def, report); err != nil {
				return n, nil, err
			}
		}
		for _, list := range []struct {
			refs  []types.SecretRef
			defs  map[string]types.Secret
			names map[string]string
			kind  string
		}{{s.Secrets, p.Secrets, n.secrets, ""}, {s.Configs, p.Configs, n.configs, "config_"}} {
			for _, ref := range list.refs {
				def := list.defs[ref.Source]
				// Secrets and configs share the namespace of Podman secrets.
				name := objectName(p.Name, list.kind+ref.Source, def.Name, def.External)
				list.names[ref.Source] = name
				if _, done := digests[name]; done {
					continue
				}
				hash, err := e.secret(ctx, p.Name, name, def, report)
				if err != nil {
					return n, nil, err
				}
				digests[name] = hash
			}
		}
	}
	return n, digests, nil
}
