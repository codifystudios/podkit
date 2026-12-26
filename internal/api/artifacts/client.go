// Package artifacts implements the native Libpod OCI artifact API.
package artifacts

import (
	"context"
	"io"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/artifact"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

// Client provides access to the native Libpod artifact API.
type Client struct {
	backend apiclient.Backend
}

// New creates an artifact client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}

func artifactPath(name, action string) string {
	return "/libpod/artifacts/" + apiclient.EscapePath(name) + action
}

// List returns the local artifacts.
func (c *Client) List(ctx context.Context) ([]artifact.Artifact, error) {
	resp, err := c.backend.Get(ctx, "/libpod/artifacts/json", nil)
	if err != nil {
		return nil, err
	}
	var list []artifact.Artifact
	err = c.backend.DecodeResponse(resp, &list)
	return list, err
}

// Inspect returns a local artifact.
func (c *Client) Inspect(ctx context.Context, name string) (artifact.Artifact, error) {
	var a artifact.Artifact
	resp, err := c.backend.Get(ctx, artifactPath(name, "/json"), nil)
	if err != nil {
		return a, err
	}
	err = c.backend.DecodeResponse(resp, &a)
	return a, err
}

// Extract returns the files of an artifact as a TAR stream. The caller must
// close the returned reader.
func (c *Client) Extract(ctx context.Context, name string, opts artifact.ExtractOptions) (io.ReadCloser, error) {
	q := url.Values{}
	query.SetString(q, "title", opts.Title)
	query.SetString(q, "digest", opts.Digest)
	if opts.ExcludeTitle {
		query.SetBool(q, "excludetitle", true)
	}

	resp, err := c.backend.DoRequest(ctx, http.MethodGet, artifactPath(name, "/extract"), q, nil, nil, true)
	if err != nil {
		return nil, err
	}
	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}
	return resp.Body, nil
}
