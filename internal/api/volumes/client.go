// Package volumes implements the volume API.
package volumes

import "github.com/codifystudios/podkit/internal/apiclient"

// Client provides access to the native Libpod volume API.
type Client struct {
	backend apiclient.Backend
}

// New creates a volume client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}

func volumePath(name, action string) string {
	return "/libpod/volumes/" + apiclient.EscapePath(name) + action
}
