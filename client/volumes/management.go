package volumes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/volume"
	"github.com/codifystudios/podkit/internal/query"
)

// Create creates a volume.
func (c *Client) Create(ctx context.Context, opts volume.CreateOptions) (volume.Volume, error) {
	var vol volume.Volume

	resp, err := c.backend.Post(ctx, "/libpod/volumes/create", nil, opts)
	if err != nil {
		return vol, err
	}
	if err := c.backend.DecodeResponse(resp, &vol); err != nil {
		return volume.Volume{}, err
	}
	return vol, nil
}

// Rename changes the name of an unused volume.
// It needs Podman 6.1.
func (c *Client) Rename(ctx context.Context, name, newName string) error {
	q := url.Values{}
	q.Set("newName", newName)

	resp, err := c.backend.Post(ctx, volumePath(name, "/rename"), q, nil)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}

// Remove deletes a volume and its data. With opts.Force, containers using
// the volume are removed as well.
func (c *Client) Remove(ctx context.Context, name string, opts volume.RemoveOptions) error {
	q := url.Values{}
	if opts.Force {
		query.SetBool(q, "force", true)
	}
	query.SetOptionalUint64(q, "timeout", opts.Timeout)

	resp, err := c.backend.Delete(ctx, volumePath(name, ""), q)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}

// Prune deletes unused volumes and their data. It requires opts.Confirm
// unless opts.DryRun is set. Individual failures are returned together with
// the reports.
func (c *Client) Prune(ctx context.Context, opts volume.PruneOptions) ([]volume.PruneReport, error) {
	if !opts.Confirm && !opts.DryRun {
		return nil, errors.New("volume prune: explicit confirmation required")
	}

	q := url.Values{}
	if opts.DryRun {
		query.SetBool(q, "dryrun", true)
	}
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Post(ctx, "/libpod/volumes/prune", q, nil)
	if err != nil {
		return nil, err
	}

	var raw []struct {
		ID   string `json:"Id"`
		Size uint64
		Err  json.RawMessage
	}
	if err := c.backend.DecodeResponse(resp, &raw); err != nil {
		return nil, err
	}

	var errs []error
	reports := make([]volume.PruneReport, 0, len(raw))
	for _, r := range raw {
		report := volume.PruneReport{ID: r.ID, Size: r.Size}
		if value := bytes.TrimSpace(r.Err); len(value) > 0 && !bytes.Equal(value, []byte("null")) {
			report.Error = string(value)
			var msg string
			if json.Unmarshal(value, &msg) == nil {
				report.Error = msg
			}
			errs = append(errs, fmt.Errorf("prune volume %q: %s", r.ID, report.Error))
		}
		reports = append(reports, report)
	}
	return reports, errors.Join(errs...)
}

// Export returns the volume contents as a TAR stream.
// The caller must close the returned reader.
func (c *Client) Export(ctx context.Context, name string) (io.ReadCloser, error) {
	resp, err := c.backend.DoRequest(ctx, http.MethodGet, volumePath(name, "/export"), nil, nil, nil, true)
	if err != nil {
		return nil, err
	}
	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// Import extracts a TAR stream into an existing volume.
func (c *Client) Import(ctx context.Context, name string, archive io.Reader) error {
	if archive == nil {
		return errors.New("volume import: archive must not be nil")
	}

	headers := http.Header{}
	headers.Set("Content-Type", "application/x-tar")

	resp, err := c.backend.DoRequest(ctx, http.MethodPost, volumePath(name, "/import"), nil, archive, headers, true)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}
