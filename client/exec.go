package client

import (
	"context"

	"github.com/codifystudios/podkit/api/types/exec"
	execapi "github.com/codifystudios/podkit/internal/api/exec"
	"github.com/codifystudios/podkit/pkg/hijack"
)

func (c *Client) execAPI() *execapi.Client {
	return execapi.New(c.resourceBackend())
}

// ExecCreate prepares a session in a container and returns its ID.
func (c *Client) ExecCreate(ctx context.Context, containerID string, opts exec.CreateOptions) (string, error) {
	return c.execAPI().Create(ctx, containerID, opts)
}

// ExecStart runs a session in the background.
func (c *Client) ExecStart(ctx context.Context, id string) error {
	return c.execAPI().Start(ctx, id)
}

// ExecAttach runs a session and connects to its streams. The session must have
// been created with at least one Attach option.
func (c *Client) ExecAttach(ctx context.Context, id string, opts exec.StartOptions) (*hijack.Conn, error) {
	return c.execAPI().Attach(ctx, id, opts)
}

// ExecInspect returns the state of a session.
func (c *Client) ExecInspect(ctx context.Context, id string) (exec.Session, error) {
	return c.execAPI().Inspect(ctx, id)
}

// ExecResize changes the terminal size of a running session.
func (c *Client) ExecResize(ctx context.Context, id string, opts exec.ResizeOptions) error {
	return c.execAPI().Resize(ctx, id, opts)
}

// ExecKill sends a signal, such as TERM or 9, to the process of a session.
// It needs Podman 6.2.
func (c *Client) ExecKill(ctx context.Context, id string, opts exec.KillOptions) error {
	return c.execAPI().Kill(ctx, id, opts)
}

// ExecRemove deletes a session.
func (c *Client) ExecRemove(ctx context.Context, id string, opts exec.RemoveOptions) error {
	return c.execAPI().Remove(ctx, id, opts)
}
