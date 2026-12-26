package client

import (
	"context"

	"github.com/codifystudios/podkit/api/types/quadlet"
	quadletsapi "github.com/codifystudios/podkit/internal/api/quadlets"
)

func (c *Client) quadletsAPI() *quadletsapi.Client {
	return quadletsapi.New(c.resourceBackend())
}

// QuadletList returns the installed Quadlets.
func (c *Client) QuadletList(ctx context.Context, opts quadlet.ListOptions) ([]quadlet.Summary, error) {
	return c.quadletsAPI().List(ctx, opts)
}

// QuadletFile returns the content of a Quadlet, such as "web.container".
func (c *Client) QuadletFile(ctx context.Context, name string) (string, error) {
	return c.quadletsAPI().File(ctx, name)
}

// QuadletExists reports whether a Quadlet is installed.
func (c *Client) QuadletExists(ctx context.Context, name string) (bool, error) {
	return c.quadletsAPI().Exists(ctx, name)
}

// QuadletInstall adds Quadlet files and the files they refer to. They are installed
// for the user of the Podman service.
func (c *Client) QuadletInstall(ctx context.Context, files []quadlet.File, opts quadlet.InstallOptions) (quadlet.InstallReport, error) {
	return c.quadletsAPI().Install(ctx, files, opts)
}

// QuadletRemove uninstalls one Quadlet and returns what was removed.
func (c *Client) QuadletRemove(ctx context.Context, name string, opts quadlet.RemoveOptions) ([]string, error) {
	return c.quadletsAPI().Remove(ctx, name, opts)
}

// QuadletRemoveMany uninstalls several Quadlets, or all of them with opts.All.
func (c *Client) QuadletRemoveMany(ctx context.Context, names []string, opts quadlet.RemoveOptions) ([]string, error) {
	return c.quadletsAPI().RemoveMany(ctx, names, opts)
}
