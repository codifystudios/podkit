package client

import (
	"context"

	"github.com/codifystudios/podkit/api/types/manifest"
	manifestsapi "github.com/codifystudios/podkit/internal/api/manifests"
)

func (c *Client) manifestsAPI() *manifestsapi.Client {
	return manifestsapi.New(c.resourceBackend())
}

// ManifestCreate creates a manifest list and returns its ID.
func (c *Client) ManifestCreate(ctx context.Context, name string, opts manifest.CreateOptions) (string, error) {
	return c.manifestsAPI().Create(ctx, name, opts)
}

// ManifestRemove deletes a local manifest list.
func (c *Client) ManifestRemove(ctx context.Context, name string, opts manifest.RemoveOptions) (manifest.RemoveReport, error) {
	return c.manifestsAPI().Remove(ctx, name, opts)
}

// ManifestAdd adds images to a list.
func (c *Client) ManifestAdd(ctx context.Context, name string, images []string, opts manifest.AddOptions) (manifest.Report, error) {
	return c.manifestsAPI().Add(ctx, name, images, opts)
}

// ManifestRemoveImages removes images from a list by their digests.
func (c *Client) ManifestRemoveImages(ctx context.Context, name string, digests []string) (manifest.Report, error) {
	return c.manifestsAPI().RemoveImages(ctx, name, digests)
}

// ManifestAnnotate changes what a list records about the images with these digests.
// Without digests only the list itself can be annotated.
func (c *Client) ManifestAnnotate(ctx context.Context, name string, digests []string, overrides manifest.Overrides) (manifest.Report, error) {
	return c.manifestsAPI().Annotate(ctx, name, digests, overrides)
}

// ManifestAddArtifact uploads files and adds them to a list as one artifact.
func (c *Client) ManifestAddArtifact(ctx context.Context, name string, files []manifest.File, opts manifest.ArtifactOptions) (manifest.Report, error) {
	return c.manifestsAPI().AddArtifact(ctx, name, files, opts)
}

// ManifestPush sends a list to a registry and returns the digest.
func (c *Client) ManifestPush(ctx context.Context, name, destination string, opts manifest.PushOptions) (string, error) {
	return c.manifestsAPI().Push(ctx, name, destination, opts)
}

// ManifestInspect returns a manifest list. If there is no local list of that name,
// Podman asks the registry, and every failure is reported as not found. Use
// Exists to check for a local list.
func (c *Client) ManifestInspect(ctx context.Context, name string, opts manifest.RegistryOptions) (manifest.List, error) {
	return c.manifestsAPI().Inspect(ctx, name, opts)
}

// ManifestExists reports whether a local manifest list exists.
func (c *Client) ManifestExists(ctx context.Context, name string) (bool, error) {
	return c.manifestsAPI().Exists(ctx, name)
}
