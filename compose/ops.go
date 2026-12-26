package compose

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/api/types/registry"
	"github.com/codifystudios/podkit/compose/types"
	"github.com/codifystudios/podkit/errdefs"
)

// Container is one container of a project.
type Container struct {
	ID       string
	Name     string
	Service  string
	Number   int
	OneOff   bool
	State    string
	Status   string
	ExitCode int
	Ports    []container.PortMapping
}

// ListOptions configures Containers.
type ListOptions struct {
	// Services limits the result. Empty lists all.
	Services []string
}

// Containers lists the containers of a project.
func (e *Engine) Containers(ctx context.Context, project string, opts ListOptions) ([]Container, error) {
	found, err := e.selected(ctx, project, opts.Services)
	if err != nil {
		return nil, err
	}
	out := make([]Container, 0, len(found))
	for _, i := range found {
		out = append(out, Container{
			ID: i.ID, Name: i.name, Service: i.service, Number: i.number, OneOff: i.oneOff(),
			State: i.State, Status: i.Status, ExitCode: int(i.ExitCode), Ports: i.Ports,
		})
	}
	return out, nil
}

// selected returns the containers of the services, dependencies first.
func (e *Engine) selected(ctx context.Context, project string, services []string) ([]instance, error) {
	if project == "" {
		return nil, errors.New("project name must not be empty")
	}
	found, err := e.instances(ctx, project)
	if err != nil {
		return nil, err
	}
	for _, service := range services {
		if !slices.ContainsFunc(found, func(i instance) bool { return i.service == service }) {
			return nil, fmt.Errorf("service %q has no containers", service)
		}
	}
	found = dependentsFirst(found)
	slices.Reverse(found)
	if len(services) > 0 {
		found = slices.DeleteFunc(found, func(i instance) bool { return !slices.Contains(services, i.service) })
	}
	return found, nil
}

// StartOptions configures Start.
type StartOptions struct {
	Services []string
}

// Start starts stopped containers, dependencies first.
func (e *Engine) Start(ctx context.Context, project string, opts StartOptions) (Report, error) {
	var report Report
	found, err := e.selected(ctx, project, opts.Services)
	if err != nil {
		return report, err
	}
	for _, i := range found {
		if i.oneOff() || i.State == "running" {
			continue
		}
		if i.State == "paused" {
			err = e.cli.Containers().Unpause(ctx, i.ID)
		} else {
			err = e.cli.Containers().Start(ctx, i.ID)
		}
		if err != nil {
			return report, fmt.Errorf("start %s: %w", i.name, err)
		}
		report.add("container", i.name, "started")
	}
	return report, nil
}

// StopOptions configures Stop.
type StopOptions struct {
	Services []string
	// Timeout is the grace period in seconds. Nil applies the one of each
	// service.
	Timeout *uint
}

// Stop stops containers, dependents first.
func (e *Engine) Stop(ctx context.Context, project string, opts StopOptions) (Report, error) {
	var report Report
	found, err := e.selected(ctx, project, opts.Services)
	if err != nil {
		return report, err
	}
	slices.Reverse(found)
	for _, i := range found {
		if i.State != "running" && i.State != "paused" {
			continue
		}
		err := e.cli.Containers().Stop(ctx, i.ID, container.StopOptions{Timeout: opts.Timeout})
		if err != nil && !errdefs.IsNotModified(err) {
			return report, fmt.Errorf("stop %s: %w", i.name, err)
		}
		report.add("container", i.name, "stopped")
	}
	return report, nil
}

// RestartOptions configures Restart.
type RestartOptions struct {
	Services []string
	// Timeout is the grace period in seconds. Nil applies the one of each
	// service.
	Timeout *uint
}

// Restart restarts containers, dependencies first.
func (e *Engine) Restart(ctx context.Context, project string, opts RestartOptions) (Report, error) {
	var report Report
	found, err := e.selected(ctx, project, opts.Services)
	if err != nil {
		return report, err
	}
	for _, i := range found {
		if i.oneOff() {
			continue
		}
		if err := e.cli.Containers().Restart(ctx, i.ID, container.RestartOptions{Timeout: opts.Timeout}); err != nil {
			return report, fmt.Errorf("restart %s: %w", i.name, err)
		}
		report.add("container", i.name, "restarted")
	}
	return report, nil
}

// RemoveOptions configures Remove.
type RemoveOptions struct {
	Services []string
	// Stop also removes running containers after stopping them.
	Stop bool
	// Volumes removes their anonymous volumes, which deletes data.
	Volumes bool
	Timeout *uint
}

// Remove removes stopped containers of services.
func (e *Engine) Remove(ctx context.Context, project string, opts RemoveOptions) (Report, error) {
	var report Report
	found, err := e.selected(ctx, project, opts.Services)
	if err != nil {
		return report, err
	}
	slices.Reverse(found)
	for _, i := range found {
		if !opts.Stop && (i.State == "running" || i.State == "paused") {
			continue
		}
		var volumes []container.NamedVolume
		if opts.Volumes {
			if volumes, err = e.anonymousVolumes(ctx, i.ID); err != nil {
				return report, err
			}
		}
		if err := e.discard(ctx, i, opts.Timeout, &report); err != nil {
			return report, err
		}
		if err := e.removeVolumes(ctx, volumes, &report); err != nil {
			return report, err
		}
	}
	return report, nil
}

// Scale runs the given number of containers of a service.
func (e *Engine) Scale(ctx context.Context, p *types.Project, service string, replicas int, opts UpOptions) (Report, error) {
	s, ok := p.Services[service]
	if !ok || replicas < 0 {
		return Report{}, fmt.Errorf("cannot scale service %q to %d", service, replicas)
	}
	if s.ContainerName != "" && replicas > 1 {
		return Report{}, fmt.Errorf("service %s: container_name allows one replica only", service)
	}

	scaled := *p
	scaled.Services = maps.Clone(p.Services)
	count := types.Int(replicas)
	s.Scale = &count
	scaled.Services[service] = s
	opts.Services = []string{service}
	return e.Up(ctx, &scaled, opts)
}

// BuildOptions configures Build.
type BuildOptions struct {
	Services []string
	NoCache  bool
	// Pull pulls newer base images.
	Pull   bool
	Output io.Writer
	// Auth holds credentials by registry.
	Auth registry.AuthConfigs
}

// Build builds the images of the services that have a build section.
func (e *Engine) Build(ctx context.Context, p *types.Project, opts BuildOptions) (Report, error) {
	var report Report
	services, err := requested(p, opts.Services)
	if err != nil {
		return report, err
	}
	for _, name := range services {
		s := p.Services[name]
		if s.Build == nil {
			continue
		}
		build := *s.Build
		build.NoCache = build.NoCache || types.Bool(opts.NoCache)
		build.Pull = build.Pull || types.Bool(opts.Pull)
		if err := e.build(ctx, p, name, &build, imageName(p, name), imageOptions{output: opts.Output, auth: opts.Auth}); err != nil {
			return report, fmt.Errorf("service %s: build: %w", name, err)
		}
		report.add("image", imageName(p, name), "built")
	}
	return report, nil
}

// PullOptions configures Pull.
type PullOptions struct {
	Services []string
	// Auth holds credentials by registry.
	Auth   registry.AuthConfigs
	Output io.Writer
}

// Pull pulls the images of the services that are not built.
func (e *Engine) Pull(ctx context.Context, p *types.Project, opts PullOptions) (Report, error) {
	var report Report
	services, err := requested(p, opts.Services)
	if err != nil {
		return report, err
	}
	for _, name := range services {
		s := p.Services[name]
		if s.Build != nil || s.PullPolicy == "never" {
			continue
		}
		always := imageOptions{pull: "always", output: opts.Output, auth: opts.Auth}
		if _, err := e.image(ctx, p, name, always, &report); err != nil {
			return report, err
		}
	}
	return report, nil
}

// PushOptions configures Push.
type PushOptions struct {
	Services []string
	// Auth holds credentials by registry.
	Auth registry.AuthConfigs
	// TLSVerify controls the verification of the registry certificate.
	TLSVerify *bool
	Output    io.Writer
}

// Push pushes the images of the services that are built and named.
func (e *Engine) Push(ctx context.Context, p *types.Project, opts PushOptions) (Report, error) {
	var report Report
	services, err := requested(p, opts.Services)
	if err != nil {
		return report, err
	}
	for _, name := range services {
		s := p.Services[name]
		if s.Build == nil || s.Image == "" {
			continue
		}
		stream, err := e.cli.Images().Push(ctx, s.Image, qualified(s.Image), image.PushOptions{
			Auth: credentials(opts.Auth, s.Image), TLSVerify: opts.TLSVerify,
		})
		if err != nil {
			return report, fmt.Errorf("push %s: %w", s.Image, err)
		}
		err = drain(stream.Next, func(r image.PushReport) string { return r.Stream }, opts.Output)
		_ = stream.Close()
		if err != nil {
			return report, fmt.Errorf("push %s: %w", s.Image, err)
		}
		report.add("image", s.Image, "pushed")
	}
	return report, nil
}

// requested returns the named services, or all of them, in order.
func requested(p *types.Project, services []string) ([]string, error) {
	for _, name := range services {
		if _, ok := p.Services[name]; !ok {
			return nil, fmt.Errorf("unknown service %q", name)
		}
	}
	if len(services) > 0 {
		return services, nil
	}
	return slices.Sorted(maps.Keys(p.Services)), nil
}
