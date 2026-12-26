package client

import (
	"context"
	"io"

	"github.com/codifystudios/podkit/api/types/volume"
	volumesapi "github.com/codifystudios/podkit/internal/api/volumes"
)

func (c *Client) volumesAPI() *volumesapi.Client {
	return volumesapi.New(c.resourceBackend())
}

// VolumeCreate creates a volume.
func (c *Client) VolumeCreate(ctx context.Context, opts volume.CreateOptions) (volume.Volume, error) {
	return c.volumesAPI().Create(ctx, opts)
}

// VolumeRename changes the name of an unused volume.
// It needs Podman 6.1.
func (c *Client) VolumeRename(ctx context.Context, name, newName string) error {
	return c.volumesAPI().Rename(ctx, name, newName)
}

// VolumeRemove deletes a volume and its data. With opts.Force, containers using
// the volume are removed as well.
func (c *Client) VolumeRemove(ctx context.Context, name string, opts volume.RemoveOptions) error {
	return c.volumesAPI().Remove(ctx, name, opts)
}

// VolumePrune deletes unused volumes and their data. It requires opts.Confirm
// unless opts.DryRun is set. Individual failures are returned together with
// the reports.
func (c *Client) VolumePrune(ctx context.Context, opts volume.PruneOptions) ([]volume.PruneReport, error) {
	return c.volumesAPI().Prune(ctx, opts)
}

// VolumeExport returns the volume contents as a TAR stream.
// The caller must close the returned reader.
func (c *Client) VolumeExport(ctx context.Context, name string) (io.ReadCloser, error) {
	return c.volumesAPI().Export(ctx, name)
}

// VolumeImport extracts a TAR stream into an existing volume.
func (c *Client) VolumeImport(ctx context.Context, name string, archive io.Reader) error {
	return c.volumesAPI().Import(ctx, name, archive)
}

// VolumeList returns the volumes matching the given options.
func (c *Client) VolumeList(ctx context.Context, opts volume.ListOptions) ([]volume.Volume, error) {
	return c.volumesAPI().List(ctx, opts)
}

// VolumeInspect returns a volume.
func (c *Client) VolumeInspect(ctx context.Context, name string) (volume.Volume, error) {
	return c.volumesAPI().Inspect(ctx, name)
}

// VolumeExists reports whether a volume exists. A missing volume is not an error.
func (c *Client) VolumeExists(ctx context.Context, name string) (bool, error) {
	return c.volumesAPI().Exists(ctx, name)
}
