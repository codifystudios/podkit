// Package kube runs Kubernetes YAML through the native Libpod API.
package kube

import "github.com/codifystudios/podkit/internal/apiclient"

// Client provides access to the Kubernetes YAML operations.
type Client struct {
	backend apiclient.Backend
}

// New creates a kube client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}
