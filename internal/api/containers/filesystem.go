package containers

import (
	"context"
	"io"
	"net/url"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

// Diff returns filesystem changes relative to the
// container's underlying image.
func (c *Client) Diff(
	ctx context.Context,
	id string,
	opts container.DiffOptions,
) ([]container.Change, error) {
	path := "/libpod/containers/" +
		apiclient.EscapePath(id) +
		"/changes"

	q := url.Values{}
	query.SetString(q, "parent", opts.Parent)
	query.SetString(q, "diffType", string(opts.Type))

	resp, err := c.backend.Get(ctx, path, q)
	if err != nil {
		return nil, err
	}

	var changes []container.Change

	if err := c.backend.DecodeResponse(resp, &changes); err != nil {
		return nil, err
	}

	return changes, nil
}

// Export returns the container filesystem as a TAR stream.
// The caller must close the returned stream.
func (c *Client) Export(
	ctx context.Context,
	id string,
) (io.ReadCloser, error) {
	path := "/libpod/containers/" +
		apiclient.EscapePath(id) +
		"/export"

	resp, err := c.backend.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return resp.Body, nil
}
