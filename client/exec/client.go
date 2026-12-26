// Package exec implements the native Libpod exec API.
package exec

import "github.com/codifystudios/podkit/internal/apiclient"

// Client provides access to the native Libpod exec API.
type Client struct {
	backend apiclient.Backend
}

// New creates an exec client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}

func sessionPath(id, action string) string {
	return "/libpod/exec/" + apiclient.EscapePath(id) + action
}
