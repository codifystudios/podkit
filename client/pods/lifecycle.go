package pods

import (
	"context"
	"net/url"

	"github.com/codifystudios/podkit/api/types/pod"
	"github.com/codifystudios/podkit/internal/query"
)

// Start starts all containers of a pod. A running pod is reported as an API
// error with status 304.
func (c *Client) Start(ctx context.Context, name string) error {
	return c.action(ctx, name, "start", nil)
}

// Stop stops a running pod. A pod that is not fully running, including a
// degraded one, is left alone and reported with status 304.
func (c *Client) Stop(ctx context.Context, name string, opts pod.StopOptions) error {
	q := url.Values{}
	if opts.Timeout > 0 {
		query.SetInt(q, "t", opts.Timeout)
	}
	return c.action(ctx, name, "stop", q)
}

// Restart restarts all containers of a pod.
func (c *Client) Restart(ctx context.Context, name string) error {
	return c.action(ctx, name, "restart", nil)
}

// Pause suspends all containers of a pod.
func (c *Client) Pause(ctx context.Context, name string) error {
	return c.action(ctx, name, "pause", nil)
}

// Unpause resumes a paused pod.
func (c *Client) Unpause(ctx context.Context, name string) error {
	return c.action(ctx, name, "unpause", nil)
}

// Kill sends a signal to all containers. An empty signal sends SIGKILL.
func (c *Client) Kill(ctx context.Context, name, signal string) error {
	q := url.Values{}
	query.SetString(q, "signal", signal)
	return c.action(ctx, name, "kill", q)
}
