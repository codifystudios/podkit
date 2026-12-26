package secrets

import (
	"context"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/secret"
	"github.com/codifystudios/podkit/internal/query"
)

// List returns the secrets matching the filters, without their values.
func (c *Client) List(ctx context.Context, opts secret.ListOptions) ([]secret.Summary, error) {
	q := url.Values{}
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Get(ctx, "/libpod/secrets/json", q)
	if err != nil {
		return nil, err
	}

	var list []secret.Summary
	err = c.backend.DecodeResponse(resp, &list)
	return list, err
}

// Inspect returns a secret.
func (c *Client) Inspect(ctx context.Context, name string, opts secret.InspectOptions) (secret.Inspect, error) {
	var details secret.Inspect

	q := url.Values{}
	if opts.ShowValue {
		query.SetBool(q, "showsecret", true)
	}

	resp, err := c.backend.Get(ctx, secretPath(name, "/json"), q)
	if err != nil {
		return details, err
	}
	err = c.backend.DecodeResponse(resp, &details)
	return details, err
}

// Exists reports whether a secret exists.
func (c *Client) Exists(ctx context.Context, name string) (bool, error) {
	resp, err := c.backend.Get(ctx, secretPath(name, "/exists"), nil)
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
