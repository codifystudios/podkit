package manifests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"github.com/codifystudios/podkit/api/types/manifest"
	"github.com/codifystudios/podkit/internal/query"
)

// Create creates a manifest list and returns its ID.
func (c *Client) Create(ctx context.Context, name string, opts manifest.CreateOptions) (string, error) {
	q := url.Values{}
	query.SetStrings(q, "images", opts.Images)
	if opts.All {
		query.SetBool(q, "all", true)
	}
	if opts.Amend {
		query.SetBool(q, "amend", true)
	}
	if len(opts.Annotations) > 0 {
		data, err := json.Marshal(opts.Annotations)
		if err != nil {
			return "", fmt.Errorf("encode annotations: %w", err)
		}
		q.Set("annotations", string(data))
	}

	resp, err := c.backend.Post(ctx, listPath(name, ""), q, nil)
	if err != nil {
		return "", err
	}

	var created struct {
		ID string `json:"Id"`
	}
	err = c.backend.DecodeResponse(resp, &created)
	return created.ID, err
}

// Remove deletes a local manifest list. ignore suppresses the error for a
// missing list.
func (c *Client) Remove(ctx context.Context, name string, ignore bool) (manifest.RemoveReport, error) {
	var report manifest.RemoveReport

	q := url.Values{}
	if ignore {
		query.SetBool(q, "ignore", true)
	}

	resp, err := c.backend.Delete(ctx, listPath(name, ""), q)
	if err != nil {
		return report, err
	}
	if err := c.backend.DecodeResponse(resp, &report); err != nil {
		return report, err
	}
	for _, text := range report.Errors {
		err = errors.Join(err, errors.New(text))
	}
	return report, err
}
