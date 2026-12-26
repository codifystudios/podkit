package client

import (
	"context"
	"io"

	"github.com/codifystudios/podkit/api/types/artifact"
	artifactsapi "github.com/codifystudios/podkit/internal/api/artifacts"
)

func (c *Client) artifactsAPI() *artifactsapi.Client {
	return artifactsapi.New(c.resourceBackend())
}

// ArtifactList returns the local artifacts.
func (c *Client) ArtifactList(ctx context.Context) ([]artifact.Artifact, error) {
	return c.artifactsAPI().List(ctx)
}

// ArtifactInspect returns a local artifact.
func (c *Client) ArtifactInspect(ctx context.Context, name string) (artifact.Artifact, error) {
	return c.artifactsAPI().Inspect(ctx, name)
}

// ArtifactExtract returns the files of an artifact as a TAR stream. The caller must
// close the returned reader.
func (c *Client) ArtifactExtract(ctx context.Context, name string, opts artifact.ExtractOptions) (io.ReadCloser, error) {
	return c.artifactsAPI().Extract(ctx, name, opts)
}

// ArtifactAdd stores content as a file of an artifact and returns its digest.
func (c *Client) ArtifactAdd(ctx context.Context, name, fileName string, content io.Reader, opts artifact.AddOptions) (string, error) {
	return c.artifactsAPI().Add(ctx, name, fileName, content, opts)
}

// ArtifactAddLocal adds a file that already is on the Podman host.
func (c *Client) ArtifactAddLocal(ctx context.Context, name, fileName, hostPath string, opts artifact.AddOptions) (string, error) {
	return c.artifactsAPI().AddLocal(ctx, name, fileName, hostPath, opts)
}

// ArtifactPull fetches an artifact from a registry and returns its digest.
func (c *Client) ArtifactPull(ctx context.Context, reference string, opts artifact.RegistryOptions) (string, error) {
	return c.artifactsAPI().Pull(ctx, reference, opts)
}

// ArtifactPush sends an artifact to the registry named by it.
func (c *Client) ArtifactPush(ctx context.Context, name string, opts artifact.RegistryOptions) (string, error) {
	return c.artifactsAPI().Push(ctx, name, opts)
}

// ArtifactRemove deletes one artifact.
func (c *Client) ArtifactRemove(ctx context.Context, name string) ([]string, error) {
	return c.artifactsAPI().Remove(ctx, name)
}

// ArtifactRemoveMany deletes several artifacts, or all of them with opts.All.
func (c *Client) ArtifactRemoveMany(ctx context.Context, names []string, opts artifact.RemoveOptions) ([]string, error) {
	return c.artifactsAPI().RemoveMany(ctx, names, opts)
}
