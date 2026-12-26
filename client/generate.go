package client

import (
	"context"

	"github.com/codifystudios/podkit/api/types/kube"
	generateapi "github.com/codifystudios/podkit/internal/api/generate"
)

func (c *Client) generateAPI() *generateapi.Client {
	return generateapi.New(c.resourceBackend())
}

// GenerateKube returns Kubernetes YAML for containers, pods or volumes.
func (c *Client) GenerateKube(ctx context.Context, names []string, opts kube.GenerateOptions) (string, error) {
	return c.generateAPI().Kube(ctx, names, opts)
}

// GenerateSystemd returns systemd units for a container or pod, keyed by unit name.
func (c *Client) GenerateSystemd(ctx context.Context, name string, opts kube.SystemdOptions) (map[string]string, error) {
	return c.generateAPI().Systemd(ctx, name, opts)
}
