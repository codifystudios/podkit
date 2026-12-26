package networks

import (
	"context"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/network"
	"github.com/codifystudios/podkit/internal/query"
)

// List returns the networks matching the given options.
func (c *Client) List(ctx context.Context, opts network.ListOptions) ([]network.Network, error) {
	q := url.Values{}
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Get(ctx, "/libpod/networks/json", q)
	if err != nil {
		return nil, err
	}

	var result []network.Network
	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Inspect returns a network and its attached containers.
func (c *Client) Inspect(ctx context.Context, name string) (network.Inspect, error) {
	var result network.Inspect

	resp, err := c.backend.Get(ctx, networkPath(name, "/json"), nil)
	if err != nil {
		return result, err
	}
	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return network.Inspect{}, err
	}
	return result, nil
}

// Exists reports whether a network exists. A missing network is not an error.
func (c *Client) Exists(ctx context.Context, name string) (bool, error) {
	resp, err := c.backend.Get(ctx, networkPath(name, "/exists"), nil)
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
