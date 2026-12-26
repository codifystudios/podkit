package compose

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/compose/types"
)

// healthcheck combines the check of a service with the one of its image. It
// returns nil if the image applies unchanged.
func healthcheck(h *types.Healthcheck, inherited *image.HealthConfig) (*container.HealthCheckSpec, error) {
	if h == nil {
		return nil, nil
	}
	if h.Disable {
		return &container.HealthCheckSpec{Test: []string{"NONE"}}, nil
	}

	out := container.HealthCheckSpec{
		Interval: int64(30 * time.Second),
		Timeout:  int64(30 * time.Second),
		Retries:  3,
		Test:     h.Test,
	}
	if inherited != nil {
		if len(out.Test) == 0 {
			out.Test = inherited.Test
		}
		if inherited.Interval > 0 {
			out.Interval = inherited.Interval
		}
		if inherited.Timeout > 0 {
			out.Timeout = inherited.Timeout
		}
		if inherited.Retries > 0 {
			out.Retries = inherited.Retries
		}
		out.StartPeriod = inherited.StartPeriod
	}
	if len(out.Test) == 0 {
		return nil, errors.New("healthcheck has no test and the image has none")
	}

	for _, d := range []struct {
		from *types.Duration
		to   *int64
	}{{h.Interval, &out.Interval}, {h.Timeout, &out.Timeout}, {h.StartPeriod, &out.StartPeriod}, {h.StartInterval, &out.StartInterval}} {
		if d.from != nil {
			*d.to = int64(*d.from)
		}
	}
	if h.Retries != nil {
		out.Retries = int(*h.Retries)
	}
	return &out, nil
}

// healthy waits until the check of a container succeeded. Podman schedules
// checks through systemd, so a missing run is triggered here.
func (e *Engine) healthy(ctx context.Context, name string) error {
	var due time.Time
	for {
		info, err := e.cli.Containers().Inspect(ctx, name, container.InspectOptions{})
		if err != nil {
			return err
		}
		check := info.Config.Healthcheck
		if check == nil || len(check.Test) == 0 || check.Test[0] == "NONE" {
			return fmt.Errorf("container %s has no healthcheck", name)
		}
		if info.State.Health != nil {
			switch container.HealthStatus(info.State.Health.Status) {
			case container.HealthStatusHealthy:
				return nil
			case container.HealthStatusUnhealthy:
				return fmt.Errorf("container %s is unhealthy", name)
			}
		}
		if !info.State.Running && !info.State.Restarting {
			return fmt.Errorf("container %s exited with code %d", name, info.State.ExitCode)
		}

		// Give the scheduled check one interval before running it here.
		interval := max(time.Duration(check.Interval), time.Second) + time.Second
		if due.IsZero() {
			due = time.Now().Add(interval)
		}
		if health := info.State.Health; health != nil && len(health.Log) > 0 {
			if next := health.Log[len(health.Log)-1].End.Time.Add(interval); next.After(due) {
				due = next
			}
		}
		if !time.Now().Before(due) {
			// The result shows up in the next inspection.
			if _, err := e.cli.Containers().HealthCheck(ctx, name); err != nil && ctx.Err() != nil {
				return ctx.Err()
			}
			due = time.Now().Add(interval)
		}
		if err := sleep(ctx, 300*time.Millisecond); err != nil {
			return fmt.Errorf("waiting for %s to be healthy: %w", name, err)
		}
	}
}

// completed waits until a container exited successfully.
func (e *Engine) completed(ctx context.Context, name string) error {
	code, err := e.cli.Containers().Wait(ctx, name, container.WaitOptions{
		Conditions: []container.WaitCondition{container.WaitConditionExited, container.WaitConditionStopped},
	})
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("container %s exited with code %d", name, code)
	}
	return nil
}
