package images

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/internal/registryauth"
	"github.com/codifystudios/podkit/pkg/stream"
)

// Build builds an image from a TAR build context.
//
// The build context is streamed directly to the Podman API.
// If buildContext implements io.Closer, the HTTP transport may close it.
//
// Canceling ctx cancels the HTTP request, but may not interrupt a blocking
// Read call on the supplied reader.
//
// buildContext may be nil when opts.Remote is set.
//
// The caller must close the returned stream.
func (c *Client) Build(
	ctx context.Context,
	buildContext io.Reader,
	opts image.BuildOptions,
) (*stream.Build, error) {
	if buildContext == nil && opts.Remote == "" {
		return nil, errors.New("build context must not be nil")
	}

	q, headers, err := buildQuery(opts)
	if err != nil {
		return nil, err
	}

	uploads, err := contextQuery(q, opts.Contexts, false)
	if err != nil {
		return nil, err
	}

	if len(uploads) > 0 {
		body, contentType := multipartBuild(buildContext, uploads)
		defer body.Close()
		buildContext = body
		headers.Set("Content-Type", contentType)
	}

	return c.build(ctx, "/libpod/build", q, buildContext, headers)
}

// BuildLocal builds from a directory on the Podman host, without uploading it.
// All paths are absolute paths on that host.
//
// The caller must close the returned stream.
func (c *Client) BuildLocal(
	ctx context.Context,
	contextDir string,
	opts image.BuildOptions,
) (*stream.Build, error) {
	if contextDir == "" {
		return nil, errors.New("context directory must not be empty")
	}

	q, headers, err := buildQuery(opts)
	if err != nil {
		return nil, err
	}

	if _, err := contextQuery(q, opts.Contexts, true); err != nil {
		return nil, err
	}
	q.Set("localcontextdir", contextDir)
	headers.Del("Content-Type")

	return c.build(ctx, "/libpod/local/build", q, nil, headers)
}

func (c *Client) build(
	ctx context.Context,
	path string,
	q url.Values,
	body io.Reader,
	headers http.Header,
) (*stream.Build, error) {
	resp, err := c.backend.DoRequest(ctx, http.MethodPost, path, q, body, headers, true)
	if err != nil {
		return nil, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return stream.NewBuild(resp.Body), nil
}

func buildQuery(opts image.BuildOptions) (url.Values, http.Header, error) {
	q := url.Values{}

	query.SetString(q, "dockerfile", opts.Containerfile)
	query.SetStrings(q, "t", opts.Tags)
	query.SetString(q, "target", opts.Target)

	query.SetFlag(q, "nocache", opts.NoCache)
	query.SetOptionalBool(q, "layers", opts.Layers)
	query.SetOptionalBool(q, "rm", opts.Remove)
	query.SetFlag(q, "forcerm", opts.ForceRemove)

	query.SetString(q, "pullpolicy", string(opts.PullPolicy))
	query.SetString(q, "platform", opts.Platform)

	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)
	query.SetFlag(q, "q", opts.Quiet)

	format := opts.Format
	if format == "" {
		format = image.BuildFormatOCI
	}

	query.SetString(q, "outputformat", string(format))

	if len(opts.BuildArgs) > 0 {
		data, err := json.Marshal(opts.BuildArgs)
		if err != nil {
			return nil, nil, fmt.Errorf("encode build arguments: %w", err)
		}

		query.SetString(q, "buildargs", string(data))
	}

	if len(opts.Labels) > 0 {
		data, err := json.Marshal(opts.Labels)
		if err != nil {
			return nil, nil, fmt.Errorf("encode build labels: %w", err)
		}

		query.SetString(q, "labels", string(data))
	}

	headers := http.Header{}
	headers.Set("Content-Type", "application/x-tar")
	headers.Set("Accept", "application/json")

	auth, err := registryauth.EncodeConfigs(opts.AuthConfigs)
	if err != nil {
		return nil, nil, err
	}

	if auth != "" {
		headers.Set(registryauth.ConfigHeaderName, auth)
	}

	query.SetString(q, "remote", opts.Remote)
	if err := settingsQuery(q, opts.BuildSettings); err != nil {
		return nil, nil, err
	}

	return q, headers, nil
}
