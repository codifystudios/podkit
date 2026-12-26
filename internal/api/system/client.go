// Package system implements the system and event API.
package system

import "github.com/codifystudios/podkit/internal/apiclient"

// Client provides access to the native Libpod system API.
type Client struct {
	backend apiclient.Backend
}

// New creates a system client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}
