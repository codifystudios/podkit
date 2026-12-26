package system

import (
	"context"

	"github.com/codifystudios/podkit/api/types/system"
)

// Info returns information about the host and its storage.
func (c *Client) Info(ctx context.Context) (system.Info, error) {
	var info system.Info
	err := c.get(ctx, "/libpod/info", &info)
	return info, err
}

// Version returns the versions of the service and its components.
func (c *Client) Version(ctx context.Context) (system.VersionReport, error) {
	var v system.VersionReport
	err := c.get(ctx, "/libpod/version", &v)
	return v, err
}

// DiskUsage returns the space used by images, containers and volumes.
func (c *Client) DiskUsage(ctx context.Context) (system.DiskUsage, error) {
	var du system.DiskUsage
	err := c.get(ctx, "/libpod/system/df", &du)
	return du, err
}

func (c *Client) get(ctx context.Context, path string, dst any) error {
	resp, err := c.backend.Get(ctx, path, nil)
	if err != nil {
		return err
	}
	return c.backend.DecodeResponse(resp, dst)
}
