// Package podkit is a client for the native Podman API.
package podkit

import (
	"crypto/tls"
	"net/http"

	"github.com/codifystudios/podkit/client"
)

// The endpoint and API version used without options.
const (
	DefaultHost       = client.DefaultHost
	DefaultAPIVersion = client.DefaultAPIVersion
)

// Client communicates with the native Podman API.
type Client = client.Client

// Option configures a Client.
type Option = client.Option

// APIError represents an unsuccessful Podman API response.
type APIError = client.APIError

// New creates a new Podman API client.
func New(opts ...Option) (*Client, error) {
	return client.New(opts...)
}

// WithHost configures the Podman endpoint.
func WithHost(host string) Option {
	return client.WithHost(host)
}

// WithVersion configures a fixed API version.
func WithVersion(version string) Option {
	return client.WithVersion(version)
}

// WithAPIVersionNegotiation enables automatic API version negotiation.
func WithAPIVersionNegotiation() Option {
	return client.WithAPIVersionNegotiation()
}

// WithHTTPClient configures a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return client.WithHTTPClient(httpClient)
}

// FromEnv configures the client from environment variables.
func FromEnv(c *Client) error {
	return client.FromEnv(c)
}

// WithSSHIdentity selects the private key of ssh:// connections.
func WithSSHIdentity(path string) Option {
	return client.WithSSHIdentity(path)
}

// WithSSHKnownHosts selects the known hosts file of ssh:// connections.
func WithSSHKnownHosts(path string) Option {
	return client.WithSSHKnownHosts(path)
}

// WithTLSConfig secures tcp:// connections with the given configuration.
func WithTLSConfig(config *tls.Config) Option {
	return client.WithTLSConfig(config)
}

// WithTLSFiles secures tcp:// connections with a CA and a client certificate.
func WithTLSFiles(caFile, certFile, keyFile string) Option {
	return client.WithTLSFiles(caFile, certFile, keyFile)
}
