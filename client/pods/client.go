// Package pods implements the native Libpod pod API.
//
// Lifecycle actions report failed containers as an API error with status 409.
package pods

import (
	"context"
	"net/url"

	"github.com/codifystudios/podkit/internal/apiclient"
)

// Client provides access to the native Libpod pod API.
type Client struct {
	backend apiclient.Backend
}

// New creates a pod client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}

func podPath(name, action string) string {
	return "/libpod/pods/" + apiclient.EscapePath(name) + "/" + action
}

func (c *Client) action(ctx context.Context, name, action string, q url.Values) error {
	resp, err := c.backend.Post(ctx, podPath(name, action), q, nil)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}
