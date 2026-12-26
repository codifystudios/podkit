package containers

import (
	"context"
	"net/url"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/internal/apiclient"
	internal "github.com/codifystudios/podkit/internal/hijack"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/pkg/hijack"
)

// Attach connects to the streams of a container. Attach before Start to see
// all output. Without any stream selected, output is attached.
func (c *Client) Attach(ctx context.Context, id string, opts container.AttachOptions) (*hijack.Conn, error) {
	if !opts.Stdin && !opts.Stdout && !opts.Stderr {
		opts.Stdout, opts.Stderr = true, true
	}

	q := url.Values{}
	query.SetBool(q, "stream", true)
	query.SetBool(q, "stdin", opts.Stdin)
	query.SetBool(q, "stdout", opts.Stdout)
	query.SetBool(q, "stderr", opts.Stderr)
	query.SetBool(q, "logs", opts.Logs)
	query.SetString(q, "detachKeys", opts.DetachKeys)

	return internal.Open(ctx, c.backend, "/libpod/containers/"+apiclient.EscapePath(id)+"/attach", q, nil)
}

// Resize changes the terminal size of a running container.
func (c *Client) Resize(ctx context.Context, id string, opts container.ResizeOptions) error {
	q := url.Values{}
	query.SetInt(q, "h", int(opts.Height))
	query.SetInt(q, "w", int(opts.Width))
	return c.action(ctx, id, "resize", q)
}

func (c *Client) action(ctx context.Context, id, name string, q url.Values) error {
	resp, err := c.backend.Post(ctx, "/libpod/containers/"+apiclient.EscapePath(id)+"/"+name, q, nil)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}
