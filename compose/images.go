package compose

import (
	"context"
	"fmt"
	"io"
	"maps"
	"strconv"
	"strings"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/api/types/registry"
	"github.com/codifystudios/podkit/compose/types"
)

// qualified completes a short image name the way Docker reads it.
func qualified(name string) string {
	first, _, found := strings.Cut(name, "/")
	switch {
	case !found:
		name = "docker.io/library/" + name
	case !strings.ContainsAny(first, ".:") && first != "localhost":
		name = "docker.io/" + name
	}
	if !strings.Contains(name, "@") && !strings.Contains(name[strings.LastIndexByte(name, '/'):], ":") {
		name += ":latest"
	}
	return name
}

// imageName is what the image of a service is called.
func imageName(p *types.Project, service string) string {
	if name := p.Services[service].Image; name != "" {
		return name
	}
	return p.Name + "-" + service
}

// imageOptions controls how images are provided.
type imageOptions struct {
	build  bool
	pull   string
	output io.Writer
	auth   registry.AuthConfigs
}

// credentials picks those of the registry of an image.
func credentials(auth registry.AuthConfigs, reference string) *registry.AuthConfig {
	host, _, _ := strings.Cut(qualified(reference), "/")
	if config, ok := auth[host]; ok {
		return &config
	}
	return nil
}

// image makes the image of a service available and returns its reference.
func (e *Engine) image(ctx context.Context, p *types.Project, service string, opts imageOptions, report *Report) (string, error) {
	s := p.Services[service]
	policy := s.PullPolicy
	if opts.pull != "" {
		policy = opts.pull
	}
	switch policy {
	case "", "missing", "if_not_present", "always", "never", "newer", "build":
	default:
		return "", fmt.Errorf("service %s: unsupported pull_policy %q", service, policy)
	}

	name := imageName(p, service)
	exists, err := e.cli.Images().Exists(ctx, name)
	if err != nil {
		return "", err
	}

	if s.Build != nil {
		if exists && !opts.build && policy != "build" {
			return name, nil
		}
		if err := e.build(ctx, p, service, s.Build, name, opts); err != nil {
			return "", fmt.Errorf("service %s: build: %w", service, err)
		}
		report.add("image", name, "built")
		return name, nil
	}

	switch {
	case policy == "never" && !exists:
		return "", fmt.Errorf("service %s: image %s is missing and pull_policy is never", service, name)
	case policy == "never", exists && policy != "always" && policy != "newer":
		return name, nil
	}

	reference := qualified(name)
	pull := image.PullOptions{Policy: image.PullPolicyAlways, Auth: credentials(opts.auth, reference)}
	if policy == "newer" {
		pull.Policy = image.PullPolicyNewer
	}
	if parts := strings.Split(s.Platform, "/"); len(parts) > 1 {
		pull.OS, pull.Architecture = parts[0], parts[1]
		if len(parts) > 2 {
			pull.Variant = parts[2]
		}
	}
	stream, err := e.cli.Images().Pull(ctx, reference, pull)
	if err != nil {
		return "", fmt.Errorf("pull %s: %w", reference, err)
	}
	defer stream.Close()
	if err := drain(stream.Next, func(r image.PullReport) string { return r.Stream }, opts.output); err != nil {
		return "", fmt.Errorf("pull %s: %w", reference, err)
	}
	report.add("image", reference, "pulled")
	return reference, nil
}

func (e *Engine) build(ctx context.Context, p *types.Project, service string, b *types.Build, name string, given imageOptions) error {
	opts := image.BuildOptions{
		AuthConfigs: given.auth,
		Tags:        append([]string{name}, b.Tags...),
		BuildArgs:   b.Args,
		Target:      b.Target,
		Labels:      map[string]string{LabelProject: p.Name, LabelService: service},
		Platform:    p.Services[service].Platform,
	}
	maps.Copy(opts.Labels, b.Labels)
	if b.NoCache {
		yes := true
		opts.NoCache = &yes
	}
	if b.Pull {
		opts.PullPolicy = image.PullPolicyAlways
	}
	switch len(b.Platforms) {
	case 0:
	case 1:
		opts.Platform = b.Platforms[0]
	default:
		return fmt.Errorf("only one platform is supported, got %d", len(b.Platforms))
	}
	opts.ShmSize = int64(b.ShmSize)
	opts.CacheFrom, opts.CacheTo = b.CacheFrom, b.CacheTo
	opts.ExtraHosts = b.ExtraHosts
	switch b.Network {
	case "", "default":
	case "none":
		opts.NetworkMode = "NetworkDisabled"
	case "host":
		opts.Namespaces = []image.NamespaceOption{{Name: "network", Host: true}}
	default:
		return fmt.Errorf("unsupported network %q", b.Network)
	}

	archive := newArchive(b)
	for i, ref := range b.Secrets {
		value, err := secretValue(p.Secrets[ref.Source])
		if err != nil {
			return err
		}
		id := ref.Target
		if id == "" {
			id = ref.Source
		}
		file := secretPrefix + strconv.Itoa(i)
		archive.extra[file] = value
		opts.Secrets = append(opts.Secrets, "id="+id+",src="+file)
	}

	for name, value := range b.AdditionalContexts {
		if opts.Contexts == nil {
			opts.Contexts = map[string]image.BuildContext{}
		}
		switch {
		case strings.HasPrefix(value, "docker-image://"):
			opts.Contexts[name] = image.BuildContext{Image: strings.TrimPrefix(value, "docker-image://")}
		case strings.Contains(value, "://"):
			opts.Contexts[name] = image.BuildContext{URL: value}
		default:
			dir := newArchive(&types.Build{Context: value}).stream()
			defer dir.Close()
			opts.Contexts[name] = image.BuildContext{Archive: dir}
		}
	}

	var body io.Reader
	if isRemote(b.Context) {
		if b.DockerfileInline != "" || len(b.Secrets) > 0 {
			return fmt.Errorf("dockerfile_inline and secrets need a local context")
		}
		opts.Remote, opts.Containerfile = b.Context, b.Dockerfile
	} else {
		containerfile, err := archive.containerfile()
		if err != nil {
			return err
		}
		opts.Containerfile = containerfile
		// The added files are no part of the context.
		opts.Excludes = []string{inlineContainerfile, secretPrefix + "*"}
		reader := archive.stream()
		defer reader.Close()
		body = reader
	}

	stream, err := e.cli.Images().Build(ctx, body, opts)
	if err != nil {
		return err
	}
	defer stream.Close()
	return drain(stream.Next, func(r image.BuildReport) string { return r.Stream }, given.output)
}
