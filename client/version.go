package client

import (
	"context"
	"fmt"

	"github.com/codifystudios/podkit/api/version"
)

// NegotiateAPIVersion lowers the API version to the one of an older server.
// It never goes above DefaultAPIVersion, and a fixed version stays.
func (c *Client) NegotiateAPIVersion(ctx context.Context) error {
	c.versionMu.Lock()
	defer c.versionMu.Unlock()

	if c.manualVersion || c.negotiated {
		return nil
	}

	ping, err := c.Ping(ctx)
	if err != nil {
		return fmt.Errorf("negotiate API version: %w", err)
	}

	if ping.LibpodAPIVersion == "" {
		return fmt.Errorf("server did not advertise a Libpod API version")
	}

	v, err := version.Parse(ping.LibpodAPIVersion)
	if err != nil {
		return fmt.Errorf("negotiate API version: %w", err)
	}

	latest, err := version.Parse(DefaultAPIVersion)
	if err != nil {
		return fmt.Errorf("negotiate API version: %w", err)
	}
	if v.Compare(latest) > 0 {
		v = latest
	}

	c.version = v.String()
	c.negotiated = true

	return nil
}
