package compose

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/network"
	"github.com/codifystudios/podkit/api/types/secret"
	"github.com/codifystudios/podkit/api/types/volume"
	"github.com/codifystudios/podkit/errdefs"
)

// DownOptions configures Down.
type DownOptions struct {
	// Volumes also removes the volumes of the project, which deletes data.
	Volumes bool
	// Timeout is the grace period in seconds for stopping.
	Timeout *uint64
}

// Down removes the containers, networks and secrets of a project. It goes by
// the labels and needs no Compose file. External objects stay.
func (e *Engine) Down(ctx context.Context, project string, opts DownOptions) (Report, error) {
	var report Report
	if project == "" {
		return report, errors.New("project name must not be empty")
	}
	found, err := e.instances(ctx, project)
	if err != nil {
		return report, err
	}

	var anonymous []container.NamedVolume
	for _, i := range dependentsFirst(found) {
		if opts.Volumes {
			volumes, err := e.anonymousVolumes(ctx, i.ID)
			if err != nil && !errdefs.IsNotFound(err) {
				return report, err
			}
			anonymous = append(anonymous, volumes...)
		}
		if err := e.discard(ctx, i, opts.Timeout, &report); err != nil {
			return report, err
		}
	}

	var errs []error
	label := filters.New()
	label.Add("label", LabelProject+"="+project)

	networks, err := e.cli.Networks().List(ctx, network.ListOptions{Filters: label})
	errs = append(errs, err)
	for _, n := range networks {
		if n.Labels[LabelProject] != project {
			continue
		}
		if err := e.cli.Networks().Remove(ctx, n.Name, network.RemoveOptions{}); err != nil {
			errs = append(errs, err)
			continue
		}
		report.add("network", n.Name, "removed")
	}

	secrets, err := e.cli.Secrets().List(ctx, secret.ListOptions{})
	errs = append(errs, err)
	for _, s := range secrets {
		if s.Spec.Labels[LabelProject] != project {
			continue
		}
		if err := e.cli.Secrets().Remove(ctx, s.Spec.Name); err != nil {
			errs = append(errs, err)
			continue
		}
		report.add("secret", s.Spec.Name, "removed")
	}

	if !opts.Volumes {
		return report, errors.Join(errs...)
	}
	volumes, err := e.cli.Volumes().List(ctx, volume.ListOptions{Filters: label})
	errs = append(errs, err)
	for _, v := range volumes {
		if v.Labels[LabelProject] == project {
			anonymous = append(anonymous, container.NamedVolume{Name: v.Name})
		}
	}
	errs = append(errs, e.removeVolumes(ctx, anonymous, &report))
	return report, errors.Join(errs...)
}

func (e *Engine) removeVolumes(ctx context.Context, volumes []container.NamedVolume, report *Report) error {
	var errs []error
	for _, v := range volumes {
		if err := e.cli.Volumes().Remove(ctx, v.Name, volume.RemoveOptions{}); err != nil {
			if !errdefs.IsNotFound(err) {
				errs = append(errs, err)
			}
			continue
		}
		report.add("volume", v.Name, "removed")
	}
	return errors.Join(errs...)
}

// dependentsFirst orders containers by the dependencies in their labels.
func dependentsFirst(list []instance) []instance {
	deps := map[string][]string{}
	for _, i := range list {
		deps[i.service] = strings.Split(i.Labels[LabelDepends], ",")
	}

	var order []string
	seen := map[string]bool{}
	var visit func(service string)
	visit = func(service string) {
		if seen[service] {
			return
		}
		seen[service] = true
		for _, dep := range deps[service] {
			if _, ok := deps[dep]; ok {
				visit(dep)
			}
		}
		order = append(order, service)
	}
	for _, i := range list {
		visit(i.service)
	}

	out := slices.Clone(list)
	slices.SortStableFunc(out, func(a, b instance) int {
		return slices.Index(order, b.service) - slices.Index(order, a.service)
	})
	return out
}
