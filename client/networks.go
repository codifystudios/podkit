package client

import (
	"context"

	"github.com/codifystudios/podkit/api/types/network"
	networksapi "github.com/codifystudios/podkit/internal/api/networks"
)

func (c *Client) networksAPI() *networksapi.Client {
	return networksapi.New(c.resourceBackend())
}

// NetworkCreate creates a network. DNS is enabled unless opts.DisableDNS is set.
func (c *Client) NetworkCreate(ctx context.Context, opts network.CreateOptions) (network.Network, error) {
	return c.networksAPI().Create(ctx, opts)
}

// NetworkUpdate changes the DNS servers of a network.
func (c *Client) NetworkUpdate(ctx context.Context, name string, opts network.UpdateOptions) error {
	return c.networksAPI().Update(ctx, name, opts)
}

// NetworkRemove removes a network. With opts.Force, attached containers and pods
// are removed as well.
func (c *Client) NetworkRemove(ctx context.Context, name string, opts network.RemoveOptions) error {
	return c.networksAPI().Remove(ctx, name, opts)
}

// NetworkConnect attaches a container to a network.
func (c *Client) NetworkConnect(ctx context.Context, name, containerID string, opts network.ConnectOptions) error {
	return c.networksAPI().Connect(ctx, name, containerID, opts)
}

// NetworkDisconnect detaches a container from a network.
func (c *Client) NetworkDisconnect(ctx context.Context, name, containerID string, opts network.DisconnectOptions) error {
	return c.networksAPI().Disconnect(ctx, name, containerID, opts)
}

// NetworkPrune removes networks that no container uses. It requires opts.Confirm.
// Individual failures are returned together with the reports.
func (c *Client) NetworkPrune(ctx context.Context, opts network.PruneOptions) ([]network.PruneReport, error) {
	return c.networksAPI().Prune(ctx, opts)
}

// NetworkList returns the networks matching the given options.
func (c *Client) NetworkList(ctx context.Context, opts network.ListOptions) ([]network.Network, error) {
	return c.networksAPI().List(ctx, opts)
}

// NetworkInspect returns a network and its attached containers.
func (c *Client) NetworkInspect(ctx context.Context, name string) (network.Inspect, error) {
	return c.networksAPI().Inspect(ctx, name)
}

// NetworkExists reports whether a network exists. A missing network is not an error.
func (c *Client) NetworkExists(ctx context.Context, name string) (bool, error) {
	return c.networksAPI().Exists(ctx, name)
}
