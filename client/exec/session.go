package exec

import (
	"context"
	"errors"
	"net/url"

	"github.com/codifystudios/podkit/api/types/exec"
	"github.com/codifystudios/podkit/internal/apiclient"
	internal "github.com/codifystudios/podkit/internal/hijack"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/pkg/hijack"
)

// Create prepares a session in a container and returns its ID.
func (c *Client) Create(ctx context.Context, containerID string, opts exec.CreateOptions) (string, error) {
	if len(opts.Cmd) == 0 {
		return "", errors.New("exec create: command must not be empty")
	}

	path := "/libpod/containers/" + apiclient.EscapePath(containerID) + "/exec"
	resp, err := c.backend.Post(ctx, path, nil, opts)
	if err != nil {
		return "", err
	}

	var created struct {
		ID string `json:"Id"`
	}
	err = c.backend.DecodeResponse(resp, &created)
	return created.ID, err
}

type startRequest struct {
	Detach bool   `json:"Detach"`
	Tty    bool   `json:"Tty"`
	Height uint16 `json:"h,omitempty"`
	Width  uint16 `json:"w,omitempty"`
}

// Start runs a session in the background.
func (c *Client) Start(ctx context.Context, id string) error {
	resp, err := c.backend.Post(ctx, sessionPath(id, "/start"), nil, startRequest{Detach: true})
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}

// Attach runs a session and connects to its streams. The session must have
// been created with at least one Attach option.
func (c *Client) Attach(ctx context.Context, id string, opts exec.StartOptions) (*hijack.Conn, error) {
	return internal.Open(ctx, c.backend, sessionPath(id, "/start"), nil,
		startRequest{Tty: opts.Tty, Height: opts.Height, Width: opts.Width})
}

// Inspect returns the state of a session.
func (c *Client) Inspect(ctx context.Context, id string) (exec.Session, error) {
	var s exec.Session

	resp, err := c.backend.Get(ctx, sessionPath(id, "/json"), nil)
	if err != nil {
		return s, err
	}
	err = c.backend.DecodeResponse(resp, &s)
	return s, err
}

// Resize changes the terminal size of a running session.
func (c *Client) Resize(ctx context.Context, id string, opts exec.ResizeOptions) error {
	q := url.Values{}
	query.SetInt(q, "h", int(opts.Height))
	query.SetInt(q, "w", int(opts.Width))
	if opts.IgnoreNotRunning {
		query.SetBool(q, "running", true)
	}

	resp, err := c.backend.Post(ctx, sessionPath(id, "/resize"), q, nil)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}

// Kill sends a signal, such as TERM or 9, to the process of a session.
// It needs Podman 6.2.
func (c *Client) Kill(ctx context.Context, id string, opts exec.KillOptions) error {
	if opts.Signal == "" {
		return errors.New("exec kill: signal must not be empty")
	}

	q := url.Values{}
	q.Set("signal", opts.Signal)

	resp, err := c.backend.Post(ctx, sessionPath(id, "/kill"), q, nil)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}

// Remove deletes a session.
func (c *Client) Remove(ctx context.Context, id string, opts exec.RemoveOptions) error {
	resp, err := c.backend.Post(ctx, sessionPath(id, "/remove"), nil, struct{ Force bool }{opts.Force})
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}
