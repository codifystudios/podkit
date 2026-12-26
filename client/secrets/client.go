// Package secrets implements the native Libpod secret API.
package secrets

import "github.com/codifystudios/podkit/internal/apiclient"

// Client provides access to the native Libpod secret API.
type Client struct {
	backend apiclient.Backend
}

// New creates a secret client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}

func secretPath(name, action string) string {
	return "/libpod/secrets/" + apiclient.EscapePath(name) + action
}
