package compose

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/registry"
	"github.com/codifystudios/podkit/compose/loader"
	"github.com/codifystudios/podkit/compose/types"
	"github.com/codifystudios/podkit/errdefs"
)

// The values of UpOptions.Recreate. Empty recreates what changed.
const (
	RecreateAlways = "always"
	RecreateNever  = "never"
)

// UpOptions configures Up. The zero value brings up the whole project.
type UpOptions struct {
	// Services limits the run to these and what they depend on.
	Services []string
	Recreate string
	// NoStart only creates the containers.
	NoStart bool
	// Build builds images even if they exist.
	Build bool
	// Pull overrides the pull_policy of all services.
	Pull string
	// RemoveOrphans removes containers of services the project lacks.
	RemoveOrphans bool
	// Timeout is the grace period in seconds for stopping.
	Timeout *uint
	// WaitTimeout limits how long a dependency may take. Zero waits as long
	// as ctx allows.
	WaitTimeout time.Duration
	// Output receives the messages of builds and pulls.
	Output io.Writer
	// Auth holds credentials by registry. Without them those of the server
	// apply.
	Auth registry.AuthConfigs
}

// desired is what the replicas of a service should look like.
type desired struct {
	spec container.CreateSpec
	hash string
}

type run struct {
	engine  *Engine
	project *types.Project
	opts    UpOptions
	report  *Report
	// existing holds the containers found, by service.
	existing map[string][]instance
	// recreated lists the services that got new containers.
	recreated map[string]bool
	// anonymous keeps the volumes of removed containers, by container name.
	anonymous map[string][]container.NamedVolume
}

// Up creates and starts what the project describes and replaces what changed.
// Nothing is rolled back on failure; the next run continues.
func (e *Engine) Up(ctx context.Context, p *types.Project, opts UpOptions) (Report, error) {
	var report Report
	switch opts.Recreate {
	case "", RecreateAlways, RecreateNever:
	default:
		return report, fmt.Errorf("unknown recreate mode %q", opts.Recreate)
	}
	services, err := selectServices(p, opts.Services)
	if err != nil {
		return report, err
	}
	for _, name := range services {
		s := p.Services[name]
		if s.Replicas() > 1 && slices.ContainsFunc(s.Ports, func(port types.Port) bool { return port.Published != "" }) {
			return report, fmt.Errorf("service %s: a published port allows one replica only", name)
		}
	}

	r := &run{
		engine: e, project: p, opts: opts, report: &report,
		existing: map[string][]instance{}, recreated: map[string]bool{},
		anonymous: map[string][]container.NamedVolume{},
	}
	found, err := e.instances(ctx, p.Name)
	if err != nil {
		return report, err
	}
	for _, i := range found {
		if i.oneOff() {
			continue
		}
		r.existing[i.service] = append(r.existing[i.service], i)
	}
	if opts.RemoveOrphans {
		for service, list := range r.existing {
			if _, ok := p.Services[service]; !ok && !slices.Contains(p.Inactive, service) {
				for _, i := range list {
					if err := r.remove(ctx, i); err != nil {
						return report, err
					}
				}
			}
		}
	}

	n, digests, err := e.prepare(ctx, p, services, &report)
	if err != nil {
		return report, err
	}
	// All images come first, so that a failing build changes no container.
	wanted := map[string]desired{}
	for _, name := range services {
		d, err := r.desired(ctx, n, digests, name)
		if err != nil {
			return report, err
		}
		wanted[name] = d
	}

	for _, name := range services {
		if err := r.converge(ctx, n, name, wanted[name]); err != nil {
			return report, fmt.Errorf("service %s: %w", name, err)
		}
	}
	return report, nil
}

// selectServices returns the services to run in dependency order.
func selectServices(p *types.Project, requested []string) ([]string, error) {
	order, err := loader.Order(p)
	if err != nil || len(requested) == 0 {
		return order, err
	}

	selected := map[string]bool{}
	var add func(name string)
	add = func(name string) {
		if selected[name] {
			return
		}
		selected[name] = true
		for _, dep := range dependencies(p.Services[name]) {
			if _, ok := p.Services[dep]; ok {
				add(dep)
			}
		}
	}
	for _, name := range requested {
		if _, ok := p.Services[name]; !ok {
			return nil, fmt.Errorf("unknown service %q", name)
		}
		add(name)
	}
	// Recreating a service takes those along that live in its namespaces.
	for _, name := range order {
		if slices.ContainsFunc(joined(p.Services[name]), func(dep string) bool { return selected[dep] }) {
			add(name)
		}
	}
	return slices.DeleteFunc(order, func(name string) bool { return !selected[name] }), nil
}

// joined lists the services whose containers a service is bound to.
func joined(s types.Service) []string {
	out := s.NamespaceServices()
	for _, from := range s.VolumesFrom {
		if name, _, _ := strings.Cut(from, ":"); name != "container" {
			out = append(out, name)
		}
	}
	return out
}

func dependencies(s types.Service) []string {
	out := append(slices.Sorted(maps.Keys(s.DependsOn)), joined(s)...)
	slices.Sort(out)
	return slices.Compact(out)
}

func (r *run) desired(ctx context.Context, n names, digests map[string]string, name string) (desired, error) {
	s := r.project.Services[name]
	options := imageOptions{build: r.opts.Build, pull: r.opts.Pull, output: r.opts.Output, auth: r.opts.Auth}
	reference, err := r.engine.image(ctx, r.project, name, options, r.report)
	if err != nil {
		return desired{}, err
	}
	info, err := r.engine.cli.Images().Inspect(ctx, reference)
	if err != nil {
		return desired{}, err
	}

	spec, err := n.spec(name, s)
	if err != nil {
		return desired{}, err
	}
	spec.Image = reference
	if spec.HealthConfig, err = healthcheck(s.Healthcheck, info.HealthCheck); err != nil {
		return desired{}, fmt.Errorf("service %s: %w", name, err)
	}

	var secrets []string
	for _, ref := range spec.Secrets {
		secrets = append(secrets, digests[ref.Source])
	}
	// The ID stands for the image, so the spelling of its name does not count.
	unnamed := spec
	unnamed.Image = ""
	hash := digest(struct {
		Spec    container.CreateSpec
		Image   string
		Secrets []string
	}{unnamed, info.ID, secrets})
	spec.Labels[LabelHash] = hash
	spec.Labels[LabelDepends] = strings.Join(dependencies(s), ",")
	return desired{spec, hash}, nil
}

func (r *run) converge(ctx context.Context, n names, name string, want desired) error {
	s := r.project.Services[name]
	replicas := s.Replicas()

	// Scaling down removes the highest numbers first.
	list := r.existing[name]
	for i := len(list) - 1; i >= 0; i-- {
		if list[i].number > replicas || list[i].number < 1 {
			if err := r.remove(ctx, list[i]); err != nil {
				return err
			}
		}
	}

	forced := slices.ContainsFunc(joined(s), func(dep string) bool { return r.recreated[dep] })
	for number := 1; number <= replicas; number++ {
		containerName := n.container(name, number)
		i := slices.IndexFunc(r.existing[name], func(i instance) bool { return i.number == number })
		action := "created"
		if i >= 0 {
			old := r.existing[name][i]
			changed := old.Labels[LabelHash] != want.hash || old.name != containerName
			switch {
			case r.opts.Recreate == RecreateAlways, forced, changed && r.opts.Recreate != RecreateNever:
				if err := r.remove(ctx, old); err != nil {
					return err
				}
				action = "recreated"
			default:
				continue
			}
		}
		if err := r.create(ctx, containerName, number, want, action); err != nil {
			return err
		}
		if action == "recreated" {
			r.recreated[name] = true
		}
	}
	if r.opts.NoStart {
		return nil
	}

	if err := r.await(ctx, n, name); err != nil {
		return err
	}
	current, err := r.engine.instances(ctx, r.project.Name)
	if err != nil {
		return err
	}
	// A dependency with restart: true restarts its dependents when replaced.
	restart := false
	for dep, spec := range s.DependsOn {
		restart = restart || bool(spec.Restart) && r.recreated[dep]
	}
	for _, c := range current {
		if c.service != name || c.oneOff() {
			continue
		}
		switch {
		case c.State == "paused":
			err = r.engine.cli.Containers().Unpause(ctx, c.ID)
		case c.State != "running":
			err = r.engine.cli.Containers().Start(ctx, c.ID)
		case restart:
			err = r.engine.cli.Containers().Restart(ctx, c.ID, container.RestartOptions{Timeout: r.opts.Timeout})
		default:
			continue
		}
		if err != nil {
			return err
		}
		r.report.add("container", c.name, "started")
	}
	return nil
}

func (r *run) create(ctx context.Context, name string, number int, want desired, action string) error {
	spec := want.spec
	spec.Name = name
	spec.Labels = maps.Clone(spec.Labels)
	spec.Labels[LabelNumber] = strconv.Itoa(number)

	// The new container takes over the anonymous volumes of the old one.
	for _, volume := range r.anonymous[name] {
		if slices.ContainsFunc(spec.Mounts, func(m container.MountSpec) bool { return m.Destination == volume.Dest }) {
			continue
		}
		i := slices.IndexFunc(spec.Volumes, func(v container.NamedVolume) bool { return v.Dest == volume.Dest })
		switch {
		case i < 0:
			spec.Volumes = append(slices.Clip(spec.Volumes), volume)
		case spec.Volumes[i].Name == "":
			spec.Volumes = slices.Clone(spec.Volumes)
			spec.Volumes[i].Name = volume.Name
		}
	}

	if err := r.hostPaths(spec); err != nil {
		return err
	}
	if _, err := r.engine.cli.Containers().Create(ctx, spec); err != nil {
		return err
	}
	r.report.add("container", name, action)
	return nil
}

// hostPaths creates missing bind sources, as the short volume syntax promises.
// The API cannot do it, so it only works if Podman runs on this machine.
func (r *run) hostPaths(spec container.CreateSpec) error {
	s := r.project.Services[spec.Labels[LabelService]]
	for _, m := range s.Volumes {
		if m.Type != types.MountBind || !bool(m.Bind.CreateHostPath) || !strings.HasPrefix(r.engine.cli.Host(), "unix://") {
			continue
		}
		if _, err := os.Stat(m.Source); errors.Is(err, fs.ErrNotExist) {
			if err := os.MkdirAll(m.Source, 0o755); err != nil {
				return err
			}
		}
	}
	return nil
}

// remove deletes a container after those bound to its namespaces.
func (r *run) remove(ctx context.Context, i instance) error {
	for service, s := range r.project.Services {
		if slices.Contains(joined(s), i.service) {
			for _, dependent := range slices.Clone(r.existing[service]) {
				if err := r.remove(ctx, dependent); err != nil {
					return err
				}
				r.recreated[service] = true
			}
		}
	}
	if !slices.ContainsFunc(r.existing[i.service], func(o instance) bool { return o.ID == i.ID }) {
		return nil
	}

	volumes, err := r.engine.anonymousVolumes(ctx, i.ID)
	if err != nil {
		return err
	}
	r.anonymous[i.name] = volumes
	if err := r.engine.discard(ctx, i, r.opts.Timeout, r.report); err != nil {
		return err
	}
	r.existing[i.service] = slices.DeleteFunc(r.existing[i.service], func(o instance) bool { return o.ID == i.ID })
	return nil
}

// await blocks until the dependencies of a service fulfil their conditions.
func (r *run) await(ctx context.Context, n names, name string) error {
	if r.opts.WaitTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.opts.WaitTimeout)
		defer cancel()
	}
	dependencies := r.project.Services[name].DependsOn
	for _, dep := range slices.Sorted(maps.Keys(dependencies)) {
		spec := dependencies[dep]
		target, ok := r.project.Services[dep]
		if !ok || spec.Condition == types.ServiceStarted {
			continue
		}
		wait := r.engine.healthy
		if spec.Condition == types.ServiceCompleted {
			wait = r.engine.completed
		}
		for number := 1; number <= target.Replicas(); number++ {
			if err := wait(ctx, n.container(dep, number)); err != nil {
				if !bool(spec.Required) && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
					continue
				}
				return fmt.Errorf("depends on %s: %w", dep, err)
			}
		}
	}
	return nil
}

// anonymousVolumes lists the volumes of a container that have no name of
// their own.
func (e *Engine) anonymousVolumes(ctx context.Context, id string) ([]container.NamedVolume, error) {
	info, err := e.cli.Containers().Inspect(ctx, id, container.InspectOptions{})
	if err != nil {
		return nil, err
	}
	var out []container.NamedVolume
	for _, m := range info.Mounts {
		if m.Type != "volume" {
			continue
		}
		volume, err := e.cli.Volumes().Inspect(ctx, m.Name)
		if errdefs.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if volume.Anonymous {
			out = append(out, container.NamedVolume{Name: m.Name, Dest: m.Destination})
		}
	}
	return out, nil
}

// discard stops a container gracefully and removes it, keeping its volumes.
func (e *Engine) discard(ctx context.Context, i instance, timeout *uint, report *Report) error {
	if i.State == "running" || i.State == "paused" || i.State == "restarting" {
		err := e.cli.Containers().Stop(ctx, i.ID, container.StopOptions{Timeout: timeout})
		if err != nil && !errdefs.IsNotModified(err) && !errdefs.IsNotFound(err) && i.State == "running" {
			return fmt.Errorf("stop %s: %w", i.name, err)
		}
	}
	_, err := e.cli.Containers().Remove(ctx, i.ID, container.RemoveOptions{Force: true, Timeout: timeout})
	if errdefs.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("remove %s: %w", i.name, err)
	}
	report.add("container", i.name, "removed")
	return nil
}
