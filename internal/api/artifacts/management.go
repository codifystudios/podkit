package artifacts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/codifystudios/podkit/api/types/artifact"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/internal/registryauth"
)

func addQuery(name, fileName string, opts artifact.AddOptions) (url.Values, error) {
	if name == "" || fileName == "" {
		return nil, errors.New("artifact add: name and file name are required")
	}

	q := url.Values{}
	q.Set("name", name)
	q.Set("fileName", fileName)
	query.SetString(q, "fileMIMEType", opts.FileMIMEType)
	query.SetString(q, "artifactMIMEType", opts.ArtifactMIMEType)
	for _, key := range slices.Sorted(maps.Keys(opts.Annotations)) {
		if strings.Contains(key, "=") {
			return nil, fmt.Errorf("artifact add: annotation key %q must not contain =", key)
		}
		q.Add("annotations", key+"="+opts.Annotations[key])
	}
	if opts.Append {
		query.SetBool(q, "append", true)
	}
	if opts.Replace {
		query.SetBool(q, "replace", true)
	}
	return q, nil
}

func (c *Client) digest(resp *http.Response, err error) (string, error) {
	if err != nil {
		return "", err
	}
	var result struct{ ArtifactDigest string }
	err = c.backend.DecodeResponse(resp, &result)
	return result.ArtifactDigest, err
}

// Add stores content as a file of an artifact and returns its digest.
func (c *Client) Add(ctx context.Context, name, fileName string, content io.Reader, opts artifact.AddOptions) (string, error) {
	if content == nil {
		return "", errors.New("artifact add: content must not be nil")
	}
	q, err := addQuery(name, fileName, opts)
	if err != nil {
		return "", err
	}

	headers := http.Header{}
	headers.Set("Content-Type", "application/octet-stream")
	return c.digest(c.backend.DoRequest(ctx, http.MethodPost, "/libpod/artifacts/add", q, content, headers, true))
}

// AddLocal adds a file that already is on the Podman host.
func (c *Client) AddLocal(ctx context.Context, name, fileName, hostPath string, opts artifact.AddOptions) (string, error) {
	q, err := addQuery(name, fileName, opts)
	if err != nil {
		return "", err
	}
	q.Set("path", hostPath)
	return c.digest(c.backend.Post(ctx, "/libpod/artifacts/local/add", q, nil))
}

func (c *Client) transfer(ctx context.Context, p string, q url.Values, delayKey string, opts artifact.RegistryOptions) (string, error) {
	if opts.RetryDelay < 0 {
		return "", errors.New("artifact: retry delay must not be negative")
	}
	if opts.RetryDelay > 0 {
		q.Set(delayKey, opts.RetryDelay.String())
	}
	if opts.Retry != nil {
		q.Set("retry", strconv.FormatUint(uint64(*opts.Retry), 10))
	}
	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)

	headers, err := registryauth.Header(opts.Auth)
	if err != nil {
		return "", err
	}
	return c.digest(c.backend.DoRequest(ctx, http.MethodPost, p, q, nil, headers, true))
}

// Pull fetches an artifact from a registry and returns its digest.
func (c *Client) Pull(ctx context.Context, reference string, opts artifact.RegistryOptions) (string, error) {
	q := url.Values{}
	q.Set("name", reference)
	return c.transfer(ctx, "/libpod/artifacts/pull", q, "retryDelay", opts)
}

// Push sends an artifact to the registry named by it.
func (c *Client) Push(ctx context.Context, name string, opts artifact.RegistryOptions) (string, error) {
	return c.transfer(ctx, artifactPath(name, "/push"), url.Values{}, "retrydelay", opts)
}

func (c *Client) removed(ctx context.Context, p string, q url.Values) ([]string, error) {
	resp, err := c.backend.Delete(ctx, p, q)
	if err != nil {
		return nil, err
	}
	var result struct{ ArtifactDigests []string }
	err = c.backend.DecodeResponse(resp, &result)
	return result.ArtifactDigests, err
}

// Remove deletes one artifact.
func (c *Client) Remove(ctx context.Context, name string) ([]string, error) {
	return c.removed(ctx, artifactPath(name, ""), nil)
}

// RemoveMany deletes several artifacts, or all of them with opts.All.
func (c *Client) RemoveMany(ctx context.Context, names []string, opts artifact.RemoveOptions) ([]string, error) {
	switch {
	case opts.All && len(names) > 0:
		return nil, errors.New("artifact remove: All and names exclude each other")
	case opts.All && !opts.Confirm:
		return nil, errors.New("artifact remove: removing all requires Confirm")
	case !opts.All && len(names) == 0:
		return nil, errors.New("artifact remove: at least one name is required")
	}

	q := url.Values{}
	query.SetStrings(q, "artifacts", names)
	if opts.All {
		query.SetBool(q, "all", true)
	}
	if opts.Ignore {
		query.SetBool(q, "ignore", true)
	}
	return c.removed(ctx, "/libpod/artifacts/remove", q)
}
