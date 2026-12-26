// Package networks implements the network API.
package networks

import "github.com/codifystudios/podkit/internal/apiclient"

// Client provides access to the native Libpod network API.
type Client struct {
	backend apiclient.Backend
}

// New creates a network client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}

func networkPath(name, action string) string {
	return "/libpod/networks/" + apiclient.EscapePath(name) + action
}
