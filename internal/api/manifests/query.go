package manifests

import (
	"context"
	"net/http"

	"github.com/codifystudios/podkit/api/types/manifest"
)

// Inspect returns a manifest list. If there is no local list of that name,
// Podman asks the registry, and every failure is reported as not found. Use
// Exists to check for a local list.
func (c *Client) Inspect(ctx context.Context, name string, opts manifest.RegistryOptions) (manifest.List, error) {
	var list manifest.List

	q, headers, err := registryRequest(opts)
	if err != nil {
		return list, err
	}
	resp, err := c.backend.DoRequest(ctx, http.MethodGet, listPath(name, "/json"), q, nil, headers, true)
	if err != nil {
		return list, err
	}
	err = c.backend.DecodeResponse(resp, &list)
	return list, err
}

// Exists reports whether a local manifest list exists.
func (c *Client) Exists(ctx context.Context, name string) (bool, error) {
	resp, err := c.backend.Get(ctx, listPath(name, "/exists"), nil)
	if err != nil {
		return false, err
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return false, nil
	}
	if err := c.backend.CloseResponse(resp); err != nil {
		return false, err
	}
	return true, nil
}
