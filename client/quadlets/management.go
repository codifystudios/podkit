package quadlets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"

	"github.com/codifystudios/podkit/api/types/quadlet"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/internal/report"
	"github.com/codifystudios/podkit/internal/upload"
)

// Install adds Quadlet files and the files they refer to. They are installed
// for the user of the Podman service.
func (c *Client) Install(ctx context.Context, files []quadlet.File, opts quadlet.InstallOptions) (quadlet.InstallReport, error) {
	var result quadlet.InstallReport

	parts := make([]upload.File, len(files))
	for i, f := range files {
		parts[i] = upload.File(f)
	}
	if err := upload.Check(parts); err != nil {
		return result, fmt.Errorf("quadlet install: %w", err)
	}

	q := url.Values{}
	if opts.Replace {
		query.SetBool(q, "replace", true)
	}
	query.SetString(q, "application", opts.Application)
	query.SetOptionalBool(q, "reload-systemd", opts.ReloadSystemd)

	body, contentType := upload.Multipart(nil, parts)
	defer body.Close()
	headers := http.Header{}
	headers.Set("Content-Type", contentType)

	resp, err := c.backend.DoRequest(ctx, http.MethodPost, "/libpod/quadlets", q, body, headers, true)
	if err != nil {
		return result, err
	}
	var raw struct {
		InstalledQuadlets map[string]string
		QuadletErrors     map[string]json.RawMessage
	}
	if err := c.backend.DecodeResponse(resp, &raw); err != nil {
		return result, err
	}

	// The keys are temporary paths on the server.
	result.Installed = make(map[string]string, len(raw.InstalledQuadlets))
	for source, target := range raw.InstalledQuadlets {
		result.Installed[path.Base(source)] = target
	}
	return result, report.Map("install quadlet", raw.QuadletErrors)
}

func removeQuery(opts quadlet.RemoveOptions) url.Values {
	q := url.Values{}
	for key, on := range map[string]bool{"force": opts.Force, "ignore": opts.Ignore, "recursive": opts.Recursive} {
		if on {
			query.SetBool(q, key, true)
		}
	}
	query.SetOptionalBool(q, "reload-systemd", opts.ReloadSystemd)
	return q
}

func (c *Client) remove(ctx context.Context, p string, q url.Values) ([]string, error) {
	resp, err := c.backend.Delete(ctx, p, q)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Removed []string
		Errors  map[string]json.RawMessage
	}
	if err := c.backend.DecodeResponse(resp, &raw); err != nil {
		return nil, err
	}
	return raw.Removed, report.Map("remove quadlet", raw.Errors)
}

// Remove uninstalls one Quadlet and returns what was removed.
func (c *Client) Remove(ctx context.Context, name string, opts quadlet.RemoveOptions) ([]string, error) {
	if opts.All {
		return nil, errors.New("quadlet remove: use RemoveMany to remove all")
	}
	return c.remove(ctx, quadletPath(name, ""), removeQuery(opts))
}

// RemoveMany uninstalls several Quadlets, or all of them with opts.All.
func (c *Client) RemoveMany(ctx context.Context, names []string, opts quadlet.RemoveOptions) ([]string, error) {
	switch {
	case opts.All && len(names) > 0:
		return nil, errors.New("quadlet remove: All and names exclude each other")
	case opts.All && !opts.Confirm:
		return nil, errors.New("quadlet remove: removing all requires Confirm")
	case !opts.All && len(names) == 0:
		return nil, errors.New("quadlet remove: at least one name is required")
	}

	q := removeQuery(opts)
	query.SetStrings(q, "quadlets", names)
	if opts.All {
		query.SetBool(q, "all", true)
	}
	return c.remove(ctx, "/libpod/quadlets", q)
}
