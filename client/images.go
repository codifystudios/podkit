package client

import (
	"context"
	"io"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	imagesapi "github.com/codifystudios/podkit/internal/api/images"
	"github.com/codifystudios/podkit/pkg/stream"
)

func (c *Client) imagesAPI() *imagesapi.Client {
	return imagesapi.New(c.resourceBackend())
}

// ImageRemoveMany removes several images, or all of them with opts.All. Failed
// removals are returned as an error together with the report.
func (c *Client) ImageRemoveMany(ctx context.Context, names []string, opts image.RemoveManyOptions) (image.RemoveReport, error) {
	return c.imagesAPI().RemoveMany(ctx, names, opts)
}

// ImageBuild builds an image from a TAR build context.
//
// The build context is streamed directly to the Podman API.
// If buildContext implements io.Closer, the HTTP transport may close it.
//
// Canceling ctx cancels the HTTP request, but may not interrupt a blocking
// Read call on the supplied reader.
//
// buildContext may be nil when opts.Remote is set.
//
// The caller must close the returned stream.
func (c *Client) ImageBuild(ctx context.Context, buildContext io.Reader, opts image.BuildOptions) (*stream.Build, error) {
	return c.imagesAPI().Build(ctx, buildContext, opts)
}

// ImageBuildLocal builds from a directory on the Podman host, without uploading it.
// All paths are absolute paths on that host.
//
// The caller must close the returned stream.
func (c *Client) ImageBuildLocal(ctx context.Context, contextDir string, opts image.BuildOptions) (*stream.Build, error) {
	return c.imagesAPI().BuildLocal(ctx, contextDir, opts)
}

// ImageHistory returns the build history of a locally stored image.
//
// The image can be identified by name or ID.
// Entries are returned in server-provided order.
func (c *Client) ImageHistory(ctx context.Context, name string) ([]image.HistoryEntry, error) {
	return c.imagesAPI().History(ctx, name)
}

// ImageLoad restores images from an archive.
//
// Archive data is streamed directly to the Podman API.
// If archive implements io.Closer, the HTTP transport may close it.
//
// Canceling ctx cancels the HTTP request, but may not interrupt
// a blocking Read call on the supplied reader.
func (c *Client) ImageLoad(ctx context.Context, archive io.Reader) (image.LoadReport, error) {
	return c.imagesAPI().Load(ctx, archive)
}

// ImageResolve returns the fully qualified references a short name may stand for,
// in the order they would be tried.
func (c *Client) ImageResolve(ctx context.Context, name string) ([]string, error) {
	return c.imagesAPI().Resolve(ctx, name)
}

// ImageTree returns the layer tree of an image as printable text.
func (c *Client) ImageTree(ctx context.Context, name string, opts image.TreeOptions) (string, error) {
	return c.imagesAPI().Tree(ctx, name, opts)
}

// ImageChanges lists the files an image adds, modifies or deletes.
func (c *Client) ImageChanges(ctx context.Context, name string, opts image.ChangesOptions) ([]container.Change, error) {
	return c.imagesAPI().Changes(ctx, name, opts)
}

// ImagePrune removes unused images and optionally persistent build cache.
//
// This destructive operation requires explicit confirmation.
// Filters restrict image selection but must not be assumed to
// restrict build cache removal.
//
// Individual report errors are returned together with the reports.
func (c *Client) ImagePrune(ctx context.Context, opts image.PruneOptions) ([]image.PruneReport, error) {
	return c.imagesAPI().Prune(ctx, opts)
}

// ImagePull starts pulling an image and returns its progress stream.
// The caller must consume and close the returned stream.
// The context controls the lifetime of the HTTP request and stream.
func (c *Client) ImagePull(ctx context.Context, reference string, opts image.PullOptions) (*stream.Pull, error) {
	return c.imagesAPI().Pull(ctx, reference, opts)
}

// ImagePush pushes a local image to the specified destination.
// The caller must consume and close the returned stream.
func (c *Client) ImagePush(ctx context.Context, source string, destination string, opts image.PushOptions) (*stream.Push, error) {
	return c.imagesAPI().Push(ctx, source, destination, opts)
}

// ImageList returns locally available images matching the given options.
func (c *Client) ImageList(ctx context.Context, opts image.ListOptions) ([]image.Summary, error) {
	return c.imagesAPI().List(ctx, opts)
}

// ImageInspect returns detailed metadata for a locally available image.
// The image can be identified by name, ID, or digest reference.
func (c *Client) ImageInspect(ctx context.Context, name string) (image.Inspect, error) {
	return c.imagesAPI().Inspect(ctx, name)
}

// ImageExists reports whether an image is available in local storage.
// The image can be identified by name, ID, or digest reference.
// A missing image is not considered an error.
func (c *Client) ImageExists(ctx context.Context, name string) (bool, error) {
	return c.imagesAPI().Exists(ctx, name)
}

// ImageRemove removes an image by name or ID using the native Libpod API.
// Forced removal may also remove containers associated with the image.
// The returned report may not include every image removed by the server.
func (c *Client) ImageRemove(ctx context.Context, name string, opts image.RemoveOptions) (image.RemoveReport, error) {
	return c.imagesAPI().Remove(ctx, name, opts)
}

// ImageSave exports a locally stored image as an archive.
//
// The caller must close the returned stream.
// The context controls the lifetime of the HTTP request.
func (c *Client) ImageSave(ctx context.Context, name string, opts image.SaveOptions) (io.ReadCloser, error) {
	return c.imagesAPI().Save(ctx, name, opts)
}

// ImageSaveMany exports multiple locally stored images into one archive.
//
// Multiple images require the docker-archive format.
// The caller must close the returned stream.
func (c *Client) ImageSaveMany(ctx context.Context, references []string, opts image.SaveManyOptions) (io.ReadCloser, error) {
	return c.imagesAPI().SaveMany(ctx, references, opts)
}

// ImageSearch looks for images in registries.
func (c *Client) ImageSearch(ctx context.Context, term string, opts image.SearchOptions) ([]image.SearchResult, error) {
	return c.imagesAPI().Search(ctx, term, opts)
}

// ImageTag adds an additional name to a locally stored image.
//
// The source image can be identified by name or ID.
// The operation does not build or push the image.
func (c *Client) ImageTag(ctx context.Context, name string, opts image.TagOptions) error {
	return c.imagesAPI().Tag(ctx, name, opts)
}

// ImageImport creates an image from a filesystem archive, such as a container
// export, and returns its ID. archive is nil when opts.URL is set.
func (c *Client) ImageImport(ctx context.Context, archive io.Reader, opts image.ImportOptions) (string, error) {
	return c.imagesAPI().Import(ctx, archive, opts)
}

// ImageLoadLocal loads an archive that is on the Podman host.
func (c *Client) ImageLoadLocal(ctx context.Context, path string) (image.LoadReport, error) {
	return c.imagesAPI().LoadLocal(ctx, path)
}

// ImageScp copies an image between Podman hosts and returns its name. The server
// connects with its own connections and SSH keys, not those of the client.
func (c *Client) ImageScp(ctx context.Context, source string, opts image.ScpOptions) (string, error) {
	return c.imagesAPI().Scp(ctx, source, opts)
}

// ImageUntag removes one or all names from a locally stored image.
//
// Removing every name requires explicit opt-in through opts.All.
func (c *Client) ImageUntag(ctx context.Context, name string, opts image.UntagOptions) error {
	return c.imagesAPI().Untag(ctx, name, opts)
}
