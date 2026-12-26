package loader

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/codifystudios/podkit/compose/types"
)

var (
	projectPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	servicePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
)

// projectName takes the first of the option, COMPOSE_PROJECT_NAME, the name in
// the files and the directory name.
func projectName(files []string, name, dir string, lookup Lookup) (string, error) {
	if name == "" {
		name, _ = lookup("COMPOSE_PROJECT_NAME")
	}
	if name == "" {
		for _, file := range files {
			var head struct{ Name string }
			data, err := os.ReadFile(file)
			if err != nil {
				return "", err
			}
			// Syntax errors are reported when the file is loaded.
			if yaml.Unmarshal(data, &head) == nil && head.Name != "" {
				if name, err = Interpolate(head.Name, lookup); err != nil {
					return "", fmt.Errorf("%s: name: %w", file, err)
				}
			}
		}
	}
	if name == "" {
		// A directory name is adapted, a chosen name must be valid.
		name = strings.TrimLeft(strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
				return r
			}
			return -1
		}, strings.ToLower(filepath.Base(dir))), "-_")
	}
	if !projectPattern.MatchString(name) {
		return "", fmt.Errorf("invalid project name %q", name)
	}
	return name, nil
}

// resolveSecrets reads the variables that secrets and configs name.
func resolveSecrets(p *types.Project, lookup Lookup) error {
	for _, entries := range []map[string]types.Secret{p.Secrets, p.Configs} {
		for name, s := range entries {
			if s.Environment == "" {
				continue
			}
			value, ok := lookup(s.Environment)
			if !ok {
				return fmt.Errorf("%s: variable %s is not set", name, s.Environment)
			}
			s.Value = value
			entries[name] = s
		}
	}
	return nil
}

// selectProfiles drops services of inactive profiles.
func selectProfiles(p *types.Project, active []string) error {
	inactive := map[string]bool{}
	for name, service := range p.Services {
		if len(service.Profiles) > 0 && !slices.Contains(active, "*") &&
			!slices.ContainsFunc(service.Profiles, func(profile string) bool { return slices.Contains(active, profile) }) {
			inactive[name] = true
		}
	}
	for name := range inactive {
		delete(p.Services, name)
		p.Inactive = append(p.Inactive, name)
	}
	for name, service := range p.Services {
		for dep, spec := range service.DependsOn {
			if !inactive[dep] {
				continue
			}
			if spec.Required {
				return fmt.Errorf("services.%s depends on %s, whose profile is not active", name, dep)
			}
			delete(service.DependsOn, dep)
		}
	}
	return nil
}

// applyEnvFiles merges env_file into environment, which wins. A variable
// without a value is taken from the environment or dropped.
func applyEnvFiles(p *types.Project, lookup Lookup) error {
	for name, service := range p.Services {
		env := map[string]*string{}
		for _, file := range service.EnvFile {
			values, err := readEnv(file.Path, lookup)
			if err != nil {
				if !bool(file.Required) && errors.Is(err, fs.ErrNotExist) {
					continue
				}
				return fmt.Errorf("services.%s: env_file: %w", name, err)
			}
			for k, v := range values {
				env[k] = &v
			}
		}
		for k, v := range service.Environment {
			if v == nil {
				if value, ok := lookup(k); ok {
					v = &value
				} else {
					continue
				}
			}
			env[k] = v
		}
		service.Environment, service.EnvFile = env, nil
		p.Services[name] = service
	}
	return nil
}

func validate(p *types.Project) error {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	if len(p.Services) == 0 {
		fail("no services")
	}
	for _, name := range slices.Sorted(maps.Keys(p.Services)) {
		s := p.Services[name]
		at := "services." + name
		if !servicePattern.MatchString(name) {
			fail("%s: invalid service name", at)
		}
		if s.Image == "" && s.Build == nil {
			fail("%s needs image or build", at)
		}
		if s.ContainerName != "" && s.Replicas() > 1 {
			fail("%s: container_name allows one replica only", at)
		}
		if s.Scale != nil && s.Deploy != nil && s.Deploy.Replicas != nil && *s.Scale != *s.Deploy.Replicas {
			fail("%s: scale and deploy.replicas differ", at)
		}
		if s.NetworkMode != "" && len(s.Networks) > 0 {
			fail("%s: network_mode excludes networks", at)
		}
		for dep, spec := range s.DependsOn {
			target, ok := p.Services[dep]
			if !ok {
				fail("%s depends on unknown service %s", at, dep)
				continue
			}
			switch spec.Condition {
			case types.ServiceStarted, types.ServiceCompleted:
			case types.ServiceHealthy:
				if target.Healthcheck != nil && bool(target.Healthcheck.Disable) {
					fail("%s waits for %s to be healthy, whose healthcheck is disabled", at, dep)
				}
			default:
				fail("%s: unknown condition %q", at, spec.Condition)
			}
		}
		for _, other := range s.NamespaceServices() {
			if _, exists := p.Services[other]; !exists {
				fail("%s joins the namespace of unknown service %s", at, other)
			}
		}
		for _, from := range s.VolumesFrom {
			other, _, _ := strings.Cut(from, ":")
			if _, exists := p.Services[other]; !exists && other != "container" {
				fail("%s: volumes_from refers to unknown service %s", at, other)
			}
		}
		if s.Build != nil {
			for _, ref := range s.Build.Secrets {
				if _, ok := p.Secrets[ref.Source]; !ok {
					fail("%s: build uses undeclared secret %s", at, ref.Source)
				}
			}
		}
		for _, gpu := range s.GPUs {
			if gpu.Driver != "" && gpu.Driver != "nvidia" {
				fail("%s: unsupported gpu driver %q", at, gpu.Driver)
			}
			if (gpu.Count == "all") == (len(gpu.DeviceIDs) > 0) || gpu.Count != "" && gpu.Count != "all" {
				fail("%s: gpus need count all or device_ids", at)
			}
		}
		for network := range s.Networks {
			if _, ok := p.Networks[network]; !ok && network != "default" {
				fail("%s uses undeclared network %s", at, network)
			}
		}
		for _, m := range s.Volumes {
			switch m.Type {
			case types.MountVolume:
				if _, ok := p.Volumes[m.Source]; !ok && m.Source != "" {
					fail("%s uses undeclared volume %s", at, m.Source)
				}
			case types.MountBind:
				if m.Source == "" {
					fail("%s: a bind mount needs a source", at)
				}
			case types.MountTmpfs:
			default:
				fail("%s: unsupported mount type %q", at, m.Type)
			}
			if m.Target == "" {
				fail("%s: a volume needs a target", at)
			}
		}
		for _, ref := range s.Secrets {
			if _, ok := p.Secrets[ref.Source]; !ok {
				fail("%s uses undeclared secret %s", at, ref.Source)
			}
		}
		for _, ref := range s.Configs {
			if _, ok := p.Configs[ref.Source]; !ok {
				fail("%s uses undeclared config %s", at, ref.Source)
			}
		}
	}

	for kind, entries := range map[string]map[string]types.Secret{"secrets": p.Secrets, "configs": p.Configs} {
		for name, s := range entries {
			sources := 0
			for _, set := range []bool{s.File != "", s.Environment != "", s.Content != "", bool(s.External)} {
				if set {
					sources++
				}
			}
			if sources != 1 {
				fail("%s.%s needs exactly one of file, environment, content or external", kind, name)
			}
		}
	}

	if _, err := Order(p); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// Order returns the services so that each follows its dependencies.
func Order(p *types.Project) ([]string, error) {
	var order []string
	state := map[string]int{}
	var visit func(name string, path []string) error

	visit = func(name string, path []string) error {
		switch state[name] {
		case 1:
			return fmt.Errorf("dependency cycle: %s", strings.Join(append(path, name), " -> "))
		case 2:
			return nil
		}
		state[name] = 1
		s := p.Services[name]
		deps := append(slices.Sorted(maps.Keys(s.DependsOn)), s.NamespaceServices()...)
		for _, from := range s.VolumesFrom {
			other, _, _ := strings.Cut(from, ":")
			deps = append(deps, other)
		}
		for _, dep := range deps {
			if _, ok := p.Services[dep]; ok {
				if err := visit(dep, append(path, name)); err != nil {
					return err
				}
			}
		}
		state[name] = 2
		order = append(order, name)
		return nil
	}

	for _, name := range slices.Sorted(maps.Keys(p.Services)) {
		if err := visit(name, nil); err != nil {
			return nil, err
		}
	}
	return order, nil
}
