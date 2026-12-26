// Package compose runs Compose projects on Podman. Load a project with the
// loader package and apply it with an Engine.
package compose

import (
	"context"
	"io"
	"slices"
	"strconv"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/client"
)

// The labels on everything the engine creates.
const (
	LabelProject = "io.podkit.compose.project"
	LabelService = "io.podkit.compose.service"
	LabelNumber  = "io.podkit.compose.number"
	LabelHash    = "io.podkit.compose.hash"
	LabelDepends = "io.podkit.compose.depends"
	LabelOneOff  = "io.podkit.compose.oneoff"
)

// Engine applies projects through the Libpod API.
type Engine struct {
	cli *client.Client
}

// New creates an engine on top of cli.
func New(cli *client.Client) *Engine {
	return &Engine{cli: cli}
}

// Change is one thing the engine did.
type Change struct {
	// Kind is "container", "network", "volume", "secret" or "image".
	Kind string
	Name string
	// Action is such as "created", "recreated", "started" or "removed".
	Action string
}

// Report lists the changes of an operation, also of a failed one.
type Report struct {
	Changes []Change
}

func (r *Report) add(kind, name, action string) {
	r.Changes = append(r.Changes, Change{Kind: kind, Name: name, Action: action})
}

// instance is an existing container of a project.
type instance struct {
	container.Summary
	name    string
	service string
	number  int
}

// oneOff reports whether the container was created by Run.
func (i instance) oneOff() bool {
	return i.Labels[LabelOneOff] == "true"
}

// instances lists the containers of a project by service and number.
func (e *Engine) instances(ctx context.Context, project string) ([]instance, error) {
	args := filters.New()
	args.Add("label", LabelProject+"="+project)
	list, err := e.cli.Containers().List(ctx, container.ListOptions{All: true, Filters: args})
	if err != nil {
		return nil, err
	}

	out := make([]instance, 0, len(list))
	for _, c := range list {
		number, _ := strconv.Atoi(c.Labels[LabelNumber])
		i := instance{Summary: c, service: c.Labels[LabelService], number: number}
		if len(c.Names) > 0 {
			i.name = c.Names[0]
		}
		out = append(out, i)
	}
	slices.SortFunc(out, func(a, b instance) int { return a.number - b.number })
	return out, nil
}

// drain reads a progress stream to its end.
func drain[T any](next func() (T, error), line func(T) string, out io.Writer) error {
	for {
		report, err := next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if text := line(report); out != nil && text != "" {
			if _, err := io.WriteString(out, text); err != nil {
				return err
			}
		}
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
