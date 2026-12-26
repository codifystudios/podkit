package images

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/internal/registryauth"
	"github.com/codifystudios/podkit/pkg/stream"
)

// Push pushes a local image to the specified destination.
// The caller must consume and close the returned stream.
func (c *Client) Push(
	ctx context.Context,
	source string,
	destination string,
	opts image.PushOptions,
) (*stream.Push, error) {
	if strings.TrimSpace(source) == "" {
		return nil, errors.New("image push source must not be empty")
	}

	if strings.TrimSpace(destination) == "" {
		return nil, errors.New("image push destination must not be empty")
	}

	if opts.RetryDelay < 0 {
		return nil, errors.New("image push retry delay must not be negative")
	}

	q := url.Values{}

	query.SetString(q, "destination", destination)
	if opts.All {
		query.SetBool(q, "all", true)
	}
	query.SetString(q, "os", opts.OS)
	query.SetString(q, "arch", opts.Architecture)
	query.SetString(q, "variant", opts.Variant)
	query.SetString(q, "format", string(opts.Format))
	query.SetString(
		q,
		"compressionFormat",
		string(opts.CompressionFormat),
	)

	query.SetOptionalInt(
		q,
		"compressionLevel",
		opts.CompressionLevel,
	)

	query.SetOptionalBool(
		q,
		"forceCompressionFormat",
		opts.ForceCompressionFormat,
	)

	query.SetFlag(q, "removeSignatures", opts.RemoveSignatures)

	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)
	query.SetOptionalUint64(q, "retry", opts.Retry)

	if opts.RetryDelay > 0 {
		query.SetString(q, "retryDelay", opts.RetryDelay.String())
	}

	query.SetBool(q, "quiet", false)

	headers := make(http.Header)
	headers.Set("Accept", "application/json")

	auth, err := registryauth.Encode(opts.Auth)
	if err != nil {
		return nil, err
	}

	if auth != "" {
		headers.Set(registryauth.HeaderName, auth)
	}

	path := "/libpod/images/" + apiclient.EscapePath(source) + "/push"

	resp, err := c.backend.DoRequest(
		ctx,
		http.MethodPost,
		path,
		q,
		nil,
		headers,
		true,
	)
	if err != nil {
		return nil, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return stream.NewPush(resp.Body), nil
}
