package containers

import (
	"context"
	"io"
	"net/url"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

// Logs returns the raw container log stream.
// The caller must close the returned stream.
func (c *Client) Logs(
	ctx context.Context,
	id string,
	opts container.LogsOptions,
) (io.ReadCloser, error) {
	// Podman rejects a request without a stream.
	if !opts.Stdout && !opts.Stderr {
		opts.Stdout, opts.Stderr = true, true
	}

	q := url.Values{}

	query.SetBool(q, "follow", opts.Follow)
	query.SetBool(q, "stdout", opts.Stdout)
	query.SetBool(q, "stderr", opts.Stderr)
	query.SetBool(q, "timestamps", opts.Timestamps)

	query.SetString(q, "tail", opts.Tail)
	query.SetString(q, "since", opts.Since)
	query.SetString(q, "until", opts.Until)

	path := "/libpod/containers/" + apiclient.EscapePath(id) + "/logs"

	resp, err := c.backend.Get(ctx, path, q)
	if err != nil {
		return nil, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return resp.Body, nil
}
