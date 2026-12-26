package images

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/internal/registryauth"
)

// Search looks for images in registries.
func (c *Client) Search(ctx context.Context, term string, opts image.SearchOptions) ([]image.SearchResult, error) {
	if term == "" {
		return nil, errors.New("search term must not be empty")
	}

	q := url.Values{"term": {term}}
	if opts.Limit > 0 {
		query.SetInt(q, "limit", opts.Limit)
	}
	query.SetBool(q, "listTags", opts.ListTags)
	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	headers, err := registryauth.Header(opts.Auth)
	if err != nil {
		return nil, err
	}

	resp, err := c.backend.DoRequest(ctx, http.MethodGet, "/libpod/images/search", q, nil, headers, true)
	if err != nil {
		return nil, err
	}

	var results []image.SearchResult
	if err := c.backend.DecodeResponse(resp, &results); err != nil {
		return nil, err
	}
	return results, nil
}
