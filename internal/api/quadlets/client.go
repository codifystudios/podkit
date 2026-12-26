// Package quadlets implements the native Libpod Quadlet API.
package quadlets

import (
	"context"
	"io"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/quadlet"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

// Client provides access to the native Libpod Quadlet API.
type Client struct {
	backend apiclient.Backend
}

// New creates a Quadlet client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}

func quadletPath(name, action string) string {
	return "/libpod/quadlets/" + apiclient.EscapePath(name) + action
}

// List returns the installed Quadlets.
func (c *Client) List(ctx context.Context, opts quadlet.ListOptions) ([]quadlet.Summary, error) {
	q := url.Values{}
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Get(ctx, "/libpod/quadlets/json", q)
	if err != nil {
		return nil, err
	}
	var list []quadlet.Summary
	err = c.backend.DecodeResponse(resp, &list)
	return list, err
}

// File returns the content of a Quadlet, such as "web.container".
func (c *Client) File(ctx context.Context, name string) (string, error) {
	resp, err := c.backend.Get(ctx, quadletPath(name, "/file"), nil)
	if err != nil {
		return "", err
	}
	if err := c.backend.CheckResponse(resp); err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	return string(data), err
}

// Exists reports whether a Quadlet is installed.
func (c *Client) Exists(ctx context.Context, name string) (bool, error) {
	resp, err := c.backend.Get(ctx, quadletPath(name, "/exists"), nil)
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
