// Package generate creates Kubernetes YAML and systemd units from existing
// containers and pods.
package generate

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strconv"

	"github.com/codifystudios/podkit/api/types/kube"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

// Client provides access to the native Libpod generate API.
type Client struct {
	backend apiclient.Backend
}

// New creates a generate client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}

// Kube returns Kubernetes YAML for containers, pods or volumes.
func (c *Client) Kube(ctx context.Context, names []string, opts kube.GenerateOptions) (string, error) {
	if len(names) == 0 {
		return "", errors.New("generate kube: at least one name is required")
	}

	q := url.Values{}
	query.SetStrings(q, "names", names)
	query.SetString(q, "type", opts.Type)
	if opts.Replicas > 0 {
		query.SetInt(q, "replicas", int(opts.Replicas))
	}
	for key, on := range map[string]bool{"service": opts.Service, "podmanOnly": opts.PodmanOnly, "noTrunc": opts.NoTrunc} {
		if on {
			query.SetBool(q, key, true)
		}
	}

	resp, err := c.backend.Get(ctx, "/libpod/generate/kube", q)
	if err != nil {
		return "", err
	}
	if err := c.backend.CheckResponse(resp); err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	return string(data), err
}

// Systemd returns systemd units for a container or pod, keyed by unit name.
func (c *Client) Systemd(ctx context.Context, name string, opts kube.SystemdOptions) (map[string]string, error) {
	q := url.Values{}
	for key, on := range map[string]bool{
		"useName":          opts.UseName,
		"new":              opts.New,
		"noHeader":         opts.NoHeader,
		"templateUnitFile": opts.TemplateUnitFile,
	} {
		if on {
			query.SetBool(q, key, true)
		}
	}
	for key, value := range map[string]*string{
		"restartPolicy":   opts.RestartPolicy,
		"containerPrefix": opts.ContainerPrefix,
		"podPrefix":       opts.PodPrefix,
		"separator":       opts.Separator,
	} {
		if value != nil {
			q.Set(key, *value)
		}
	}
	if opts.RestartSec > 0 {
		q.Set("restartSec", strconv.FormatUint(uint64(opts.RestartSec), 10))
	}
	if opts.StartTimeout > 0 {
		q.Set("startTimeout", strconv.FormatUint(uint64(opts.StartTimeout), 10))
	}
	if opts.StopTimeout != nil {
		q.Set("stopTimeout", strconv.FormatUint(uint64(*opts.StopTimeout), 10))
	}
	query.SetStrings(q, "wants", opts.Wants)
	query.SetStrings(q, "after", opts.After)
	query.SetStrings(q, "requires", opts.Requires)
	query.SetStrings(q, "additionalEnvVariables", opts.Env)

	resp, err := c.backend.Get(ctx, "/libpod/generate/"+apiclient.EscapePath(name)+"/systemd", q)
	if err != nil {
		return nil, err
	}
	var units map[string]string
	err = c.backend.DecodeResponse(resp, &units)
	return units, err
}
