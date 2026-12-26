package volumes

import (
	"context"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/volume"
	"github.com/codifystudios/podkit/internal/query"
)

// List returns the volumes matching the given options.
func (c *Client) List(ctx context.Context, opts volume.ListOptions) ([]volume.Volume, error) {
	q := url.Values{}
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Get(ctx, "/libpod/volumes/json", q)
	if err != nil {
		return nil, err
	}

	var result []volume.Volume
	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Inspect returns a volume.
func (c *Client) Inspect(ctx context.Context, name string) (volume.Volume, error) {
	var result volume.Volume

	resp, err := c.backend.Get(ctx, volumePath(name, "/json"), nil)
	if err != nil {
		return result, err
	}
	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return volume.Volume{}, err
	}
	return result, nil
}

// Exists reports whether a volume exists. A missing volume is not an error.
func (c *Client) Exists(ctx context.Context, name string) (bool, error) {
	resp, err := c.backend.Get(ctx, volumePath(name, "/exists"), nil)
	if err != nil {
		return false, err
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return false, nil
	}
	if err := c.backend.CloseResponse(resp); err != nil {
		return false, err
	}
	return true, nil
}
