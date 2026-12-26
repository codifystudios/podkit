package client

import (
	"context"

	"github.com/codifystudios/podkit/api/types/events"
	"github.com/codifystudios/podkit/api/types/system"
	systemapi "github.com/codifystudios/podkit/internal/api/system"
	"github.com/codifystudios/podkit/pkg/stream"
)

func (c *Client) systemAPI() *systemapi.Client {
	return systemapi.New(c.resourceBackend())
}

// Events opens the event stream. Cancel ctx or close the stream to stop it.
func (c *Client) Events(ctx context.Context, opts events.Options) (*stream.Events, error) {
	return c.systemAPI().Events(ctx, opts)
}

// SystemCheck verifies the consistency of the local storage.
func (c *Client) SystemCheck(ctx context.Context, opts system.CheckOptions) (system.CheckReport, error) {
	return c.systemAPI().Check(ctx, opts)
}

// SystemPrune removes unused pods, containers, images and networks, and volumes if
// requested. Individual failures are returned together with the report.
func (c *Client) SystemPrune(ctx context.Context, opts system.PruneOptions) (system.PruneReport, error) {
	return c.systemAPI().Prune(ctx, opts)
}

// AutoUpdate updates containers that carry an auto-update label.
// Failures are returned together with the reports.
func (c *Client) AutoUpdate(ctx context.Context, opts system.AutoUpdateOptions) ([]system.AutoUpdateReport, error) {
	return c.systemAPI().AutoUpdate(ctx, opts)
}

// Info returns information about the host and its storage.
func (c *Client) Info(ctx context.Context) (system.Info, error) {
	return c.systemAPI().Info(ctx)
}

// ServerVersion returns the versions of the service and its components.
func (c *Client) ServerVersion(ctx context.Context) (system.VersionReport, error) {
	return c.systemAPI().Version(ctx)
}

// DiskUsage returns the space used by images, containers and volumes.
func (c *Client) DiskUsage(ctx context.Context) (system.DiskUsage, error) {
	return c.systemAPI().DiskUsage(ctx)
}
