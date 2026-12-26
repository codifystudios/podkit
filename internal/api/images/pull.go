package images

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/internal/registryauth"
	"github.com/codifystudios/podkit/pkg/stream"
)

// Pull starts pulling an image and returns its progress stream.
// The caller must consume and close the returned stream.
// The context controls the lifetime of the HTTP request and stream.
func (c *Client) Pull(
	ctx context.Context,
	reference string,
	opts image.PullOptions,
) (*stream.Pull, error) {
	if strings.TrimSpace(reference) == "" {
		return nil, fmt.Errorf("image reference must not be empty")
	}

	if opts.RetryDelay < 0 {
		return nil, fmt.Errorf("pull retry delay must not be negative")
	}

	q := url.Values{}

	q.Set("reference", reference)

	query.SetString(q, "policy", string(opts.Policy))
	query.SetString(q, "arch", opts.Architecture)
	query.SetString(q, "os", opts.OS)
	query.SetString(q, "variant", opts.Variant)
	query.SetBool(q, "allTags", opts.AllTags)
	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)
	query.SetOptionalUint64(q, "retry", opts.Retry)

	if opts.RetryDelay > 0 {
		q.Set("retryDelay", opts.RetryDelay.String())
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

	resp, err := c.backend.DoRequest(
		ctx,
		http.MethodPost,
		"/libpod/images/pull",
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

	return stream.NewPull(resp.Body), nil
}
