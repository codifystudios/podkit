package system

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/system"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/internal/registryauth"
)

// Check verifies the consistency of the local storage.
func (c *Client) Check(ctx context.Context, opts system.CheckOptions) (system.CheckReport, error) {
	var report system.CheckReport

	if (opts.Repair || opts.RepairLossy) && !opts.Confirm {
		return report, errors.New("system check: explicit confirmation required to repair")
	}

	q := url.Values{}
	query.SetBool(q, "quick", opts.Quick)
	query.SetBool(q, "repair", opts.Repair)
	query.SetBool(q, "repair_lossy", opts.RepairLossy)
	if opts.UnreferencedLayerMaxAge > 0 {
		q.Set("unreferenced_layer_max_age", opts.UnreferencedLayerMaxAge.String())
	}

	resp, err := c.backend.Post(ctx, "/libpod/system/check", q, nil)
	if err != nil {
		return report, err
	}
	err = c.backend.DecodeResponse(resp, &report)
	return report, err
}

type prunedRaw struct {
	ID   string `json:"Id"`
	Name string
	Size uint64
	// Depending on the resource the server calls this Err or Error.
	Err   json.RawMessage
	Error json.RawMessage
}

// Prune removes unused pods, containers, images and networks, and volumes if
// requested. Individual failures are returned together with the report.
func (c *Client) Prune(ctx context.Context, opts system.PruneOptions) (system.PruneReport, error) {
	var report system.PruneReport

	if !opts.Confirm {
		return report, errors.New("system prune: explicit confirmation required")
	}

	q := url.Values{}
	query.SetBool(q, "all", opts.All)
	query.SetBool(q, "volumes", opts.Volumes)
	query.SetBool(q, "external", opts.External)
	query.SetBool(q, "build", opts.Build)
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return report, err
	}

	resp, err := c.backend.Post(ctx, "/libpod/system/prune", q, nil)
	if err != nil {
		return report, err
	}

	var raw struct {
		PodPruneReport        []prunedRaw
		ContainerPruneReports []prunedRaw
		ImagePruneReports     []prunedRaw
		NetworkPruneReports   []prunedRaw
		VolumePruneReports    []prunedRaw
		ReclaimedSpace        uint64
	}
	if err := c.backend.DecodeResponse(resp, &raw); err != nil {
		return report, err
	}

	var failures []error
	convert := func(kind string, list []prunedRaw) []system.PrunedResource {
		var out []system.PrunedResource
		for _, r := range list {
			res := system.PrunedResource{ID: r.ID, Size: r.Size}
			if res.ID == "" {
				res.ID = r.Name
			}
			if res.Error = errorText(r.Err); res.Error == "" {
				res.Error = errorText(r.Error)
			}
			if res.Error != "" {
				failures = append(failures, fmt.Errorf("prune %s %q: %s", kind, res.ID, res.Error))
			}
			out = append(out, res)
		}
		return out
	}

	report = system.PruneReport{
		Pods:           convert("pod", raw.PodPruneReport),
		Containers:     convert("container", raw.ContainerPruneReports),
		Images:         convert("image", raw.ImagePruneReports),
		Networks:       convert("network", raw.NetworkPruneReports),
		Volumes:        convert("volume", raw.VolumePruneReports),
		ReclaimedSpace: raw.ReclaimedSpace,
	}
	return report, errors.Join(failures...)
}

// errorText decodes a serialized Go error, sent either as text or as object.
func errorText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return string(raw)
}

// AutoUpdate updates containers that carry an auto-update label.
// Failures are returned together with the reports.
func (c *Client) AutoUpdate(ctx context.Context, opts system.AutoUpdateOptions) ([]system.AutoUpdateReport, error) {
	if !opts.Confirm && !opts.DryRun {
		return nil, errors.New("auto update: explicit confirmation required")
	}

	q := url.Values{}
	query.SetBool(q, "dryRun", opts.DryRun)
	query.SetOptionalBool(q, "rollback", opts.Rollback)
	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	headers := http.Header{}
	headers.Set("Accept", "application/json")
	auth, err := registryauth.EncodeConfigs(opts.AuthConfigs)
	if err != nil {
		return nil, err
	}
	if auth != "" {
		headers.Set(registryauth.ConfigHeaderName, auth)
	}

	resp, err := c.backend.DoRequest(ctx, http.MethodPost, "/libpod/autoupdate", q, nil, headers, true)
	if err != nil {
		return nil, err
	}

	var result struct {
		Reports []system.AutoUpdateReport
		Errors  []string
	}
	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	var failures []error
	for _, msg := range result.Errors {
		failures = append(failures, fmt.Errorf("auto update: %s", msg))
	}
	return result.Reports, errors.Join(failures...)
}
