package pods

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"

	"github.com/codifystudios/podkit/api/types/pod"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

func failure(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) == nil && text != "" {
		return text
	}
	return "failed without a message"
}

// Remove deletes a pod together with its containers.
func (c *Client) Remove(ctx context.Context, name string, opts pod.RemoveOptions) (pod.RemoveReport, error) {
	var report pod.RemoveReport

	q := url.Values{}
	if opts.Force {
		query.SetBool(q, "force", true)
	}
	if opts.Timeout != nil {
		q.Set("timeout", strconv.FormatUint(uint64(*opts.Timeout), 10))
	}

	resp, err := c.backend.Delete(ctx, "/libpod/pods/"+apiclient.EscapePath(name), q)
	if err != nil {
		return report, err
	}

	var raw struct {
		ID          string `json:"Id"`
		RemovedCtrs map[string]json.RawMessage
	}
	if err := c.backend.DecodeResponse(resp, &raw); err != nil {
		return report, err
	}

	report.ID = raw.ID
	var errs []error
	for _, id := range slices.Sorted(maps.Keys(raw.RemovedCtrs)) {
		if text := failure(raw.RemovedCtrs[id]); text != "" {
			errs = append(errs, fmt.Errorf("remove container %q: %s", id, text))
			continue
		}
		report.Containers = append(report.Containers, id)
	}
	return report, errors.Join(errs...)
}

// Prune removes all pods that have run and are stopped now. The API does not
// support filters here.
// It requires opts.Confirm.
func (c *Client) Prune(ctx context.Context, opts pod.PruneOptions) ([]pod.PruneReport, error) {
	if !opts.Confirm {
		return nil, errors.New("pod prune: explicit confirmation required")
	}

	resp, err := c.backend.Post(ctx, "/libpod/pods/prune", nil, nil)
	if err != nil {
		return nil, err
	}

	var raw []struct {
		ID  string `json:"Id"`
		Err json.RawMessage
	}
	if err := c.backend.DecodeResponse(resp, &raw); err != nil {
		return nil, err
	}

	var errs []error
	reports := make([]pod.PruneReport, 0, len(raw))
	for _, r := range raw {
		text := failure(r.Err)
		reports = append(reports, pod.PruneReport{ID: r.ID, Error: text})
		if text != "" {
			errs = append(errs, fmt.Errorf("prune pod %q: %s", r.ID, text))
		}
	}
	return reports, errors.Join(errs...)
}
