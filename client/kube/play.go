package kube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"

	"github.com/codifystudios/podkit/api/types/kube"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/internal/registryauth"
	"github.com/codifystudios/podkit/internal/report"
)

// Play creates the workloads of a YAML document. Containers that fail are
// returned as an error together with the report.
func (c *Client) Play(ctx context.Context, yaml io.Reader, opts kube.PlayOptions) (kube.Report, error) {
	return c.play(ctx, "application/yaml", yaml, opts)
}

// PlayArchive plays a TAR archive that holds play.yaml at its root together
// with the build contexts it refers to.
func (c *Client) PlayArchive(ctx context.Context, archive io.Reader, opts kube.PlayOptions) (kube.Report, error) {
	return c.play(ctx, "application/x-tar", archive, opts)
}

func playQuery(opts kube.PlayOptions) (url.Values, error) {
	q := url.Values{}
	if err := query.SetMap(q, "annotations", opts.Annotations); err != nil {
		return nil, err
	}
	if err := query.SetMap(q, "labels", opts.Labels); err != nil {
		return nil, err
	}
	query.SetStrings(q, "network", opts.Networks)
	query.SetStrings(q, "publishPorts", opts.PublishPorts)
	query.SetStrings(q, "staticIPs", opts.StaticIPs)
	query.SetStrings(q, "staticMACs", opts.StaticMACs)
	query.SetStrings(q, "logOptions", opts.LogOptions)
	query.SetString(q, "logDriver", opts.LogDriver)
	query.SetString(q, "userns", opts.Userns)
	query.SetString(q, "validate", opts.Validate)
	for key, on := range map[string]bool{
		"noHostname":       opts.NoHostname,
		"noHosts":          opts.NoHosts,
		"noTrunc":          opts.NoTrunc,
		"replace":          opts.Replace,
		"publishAllPorts":  opts.PublishAllPorts,
		"serviceContainer": opts.ServiceContainer,
		"wait":             opts.Wait,
		"noPodPrefix":      opts.NoPodPrefix,
		"multiplePods":     opts.MultiplePods,
	} {
		if on {
			query.SetBool(q, key, true)
		}
	}
	query.SetOptionalBool(q, "start", opts.Start)
	query.SetOptionalBool(q, "build", opts.Build)
	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)
	return q, nil
}

func (c *Client) play(ctx context.Context, contentType string, body io.Reader, opts kube.PlayOptions) (kube.Report, error) {
	var result kube.Report
	if body == nil {
		return result, errors.New("kube play: input must not be nil")
	}

	q, err := playQuery(opts)
	if err != nil {
		return result, err
	}
	headers, err := registryauth.Header(opts.Auth)
	if err != nil {
		return result, err
	}
	headers.Set("Content-Type", contentType)

	resp, err := c.backend.DoRequest(ctx, http.MethodPost, "/libpod/play/kube", q, body, headers, true)
	if err != nil {
		return result, err
	}
	if err := c.backend.DecodeResponse(resp, &result); err != nil {
		return result, err
	}

	var errs []error
	for _, pod := range result.Pods {
		for _, text := range pod.ContainerErrors {
			errs = append(errs, fmt.Errorf("kube play: pod %s: %s", pod.ID, text))
		}
	}
	return result, errors.Join(errs...)
}

type teardown struct {
	StopReport []struct {
		ID   string `json:"Id"`
		Errs []json.RawMessage
	}
	RmReport []struct {
		ID          string `json:"Id"`
		Err         json.RawMessage
		RemovedCtrs map[string]json.RawMessage
	}
	VolumeRmReport []struct {
		ID  string
		Err json.RawMessage
	}
	SecretRmReport []struct {
		ID  string
		Err json.RawMessage
	}
}

// Down removes the workloads of a YAML document, including its secrets.
// force also removes its volumes. Networks are kept.
func (c *Client) Down(ctx context.Context, yaml io.Reader, force bool) (kube.Report, error) {
	var result kube.Report
	if yaml == nil {
		return result, errors.New("kube down: input must not be nil")
	}

	q := url.Values{}
	if force {
		query.SetBool(q, "force", true)
	}
	headers := http.Header{}
	headers.Set("Content-Type", "application/yaml")

	resp, err := c.backend.DoRequest(ctx, http.MethodDelete, "/libpod/play/kube", q, yaml, headers, true)
	if err != nil {
		return result, err
	}
	var raw teardown
	if err := c.backend.DecodeResponse(resp, &raw); err != nil {
		return result, err
	}

	var errs []error
	for _, r := range raw.StopReport {
		err := report.List("stop pod "+r.ID, r.Errs)
		if err == nil {
			result.StoppedPods = append(result.StoppedPods, r.ID)
		}
		errs = append(errs, err)
	}
	for _, r := range raw.RmReport {
		err := errors.Join(report.List("remove pod "+r.ID, []json.RawMessage{r.Err}), report.Map("remove container", r.RemovedCtrs))
		if err == nil {
			result.RemovedPods = append(result.RemovedPods, r.ID)
		}
		errs = append(errs, err)
	}
	volumes := make([]removal, len(raw.VolumeRmReport))
	for i, r := range raw.VolumeRmReport {
		volumes[i] = removal(r)
	}
	secrets := make([]removal, len(raw.SecretRmReport))
	for i, r := range raw.SecretRmReport {
		secrets[i] = removal(r)
	}
	var volumeErr, secretErr error
	result.RemovedVolumes, volumeErr = removals("remove volume", volumes)
	result.RemovedSecrets, secretErr = removals("remove secret", secrets)
	return result, errors.Join(append(errs, volumeErr, secretErr)...)
}

type removal struct {
	ID  string
	Err json.RawMessage
}

// Podman may list an object twice and fail the second removal, so only objects
// that were never removed count as errors.
func removals(what string, list []removal) (removed []string, err error) {
	for _, r := range list {
		if report.Text(r.Err) == "" {
			removed = append(removed, r.ID)
		}
	}
	var errs []error
	for _, r := range list {
		if !slices.Contains(removed, r.ID) {
			errs = append(errs, report.List(what+" "+r.ID, []json.RawMessage{r.Err}))
		}
	}
	return removed, errors.Join(errs...)
}

// Apply deploys a YAML document to a Kubernetes cluster.
func (c *Client) Apply(ctx context.Context, yaml io.Reader, opts kube.ApplyOptions) error {
	if yaml == nil {
		return errors.New("kube apply: input must not be nil")
	}

	q := url.Values{}
	query.SetString(q, "kubeconfig", opts.Kubeconfig)
	query.SetString(q, "caCertFile", opts.CACertFile)
	query.SetString(q, "namespace", opts.Namespace)

	headers := http.Header{}
	headers.Set("Content-Type", "application/yaml")

	resp, err := c.backend.DoRequest(ctx, http.MethodPost, "/libpod/kube/apply", q, yaml, headers, true)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}
