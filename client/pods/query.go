package pods

import (
	"context"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/pod"
	"github.com/codifystudios/podkit/internal/query"
)

// List returns the pods matching the filters.
func (c *Client) List(ctx context.Context, opts pod.ListOptions) ([]pod.Summary, error) {
	q := url.Values{}
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Get(ctx, "/libpod/pods/json", q)
	if err != nil {
		return nil, err
	}

	var list []pod.Summary
	err = c.backend.DecodeResponse(resp, &list)
	return list, err
}

// Inspect returns the state of a pod.
func (c *Client) Inspect(ctx context.Context, name string) (pod.Details, error) {
	var details pod.Details

	resp, err := c.backend.Get(ctx, podPath(name, "json"), nil)
	if err != nil {
		return details, err
	}
	err = c.backend.DecodeResponse(resp, &details)
	return details, err
}

// Exists reports whether a pod exists.
func (c *Client) Exists(ctx context.Context, name string) (bool, error) {
	resp, err := c.backend.Get(ctx, podPath(name, "exists"), nil)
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

// Create creates a pod and returns its ID.
func (c *Client) Create(ctx context.Context, spec pod.CreateSpec) (string, error) {
	resp, err := c.backend.Post(ctx, "/libpod/pods/create", nil, spec)
	if err != nil {
		return "", err
	}

	var created struct {
		ID string `json:"Id"`
	}
	err = c.backend.DecodeResponse(resp, &created)
	return created.ID, err
}
