// Package client connects to Podman and gives access to the API families.
package client

import (
	"crypto/tls"
	"net/http"
	"net/url"
	"sync"

	"github.com/codifystudios/podkit/internal/socket"
	"github.com/codifystudios/podkit/internal/sshconn"
)

// The endpoint and API version used without options.
const (
	DefaultHost       = "unix://" + socket.DefaultPath
	DefaultAPIVersion = "6.2.0"
)

// Client communicates with the native Podman API.
//
// A Client should be reused across multiple API calls.
type Client struct {
	host       string
	baseURL    *url.URL
	httpClient *http.Client

	ssh         sshconn.Options
	envIdentity string
	tlsConfig   *tls.Config

	versionMu sync.RWMutex
	version   string

	manualVersion bool
	negotiate     bool
	negotiated    bool
}

// New creates a new Podman API client.
func New(opts ...Option) (*Client, error) {
	c := &Client{
		version: DefaultAPIVersion,
	}

	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}

	if c.host == "" {
		c.host = socket.Discover()
	}

	if err := c.configureTransport(); err != nil {
		return nil, err
	}

	return c, nil
}

// Host returns the configured Podman endpoint.
func (c *Client) Host() string {
	return c.host
}

// ClientVersion returns the configured API version.
func (c *Client) ClientVersion() string {
	c.versionMu.RLock()
	defer c.versionMu.RUnlock()

	return c.version
}

// Close releases idle HTTP connections.
func (c *Client) Close() error {
	c.httpClient.CloseIdleConnections()
	return nil
}
