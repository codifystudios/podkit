// Package manifests implements the native Libpod manifest list API.
//
// Changes to a list that fail for some images only are reported as an API
// error with status 409 together with the report.
package manifests

import (
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/manifest"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/internal/registryauth"
)

// Client provides access to the native Libpod manifest API.
type Client struct {
	backend apiclient.Backend
}

// New creates a manifest client backed by shared HTTP infrastructure.
func New(backend apiclient.Backend) *Client {
	return &Client{backend: backend}
}

func listPath(name, action string) string {
	return "/libpod/manifests/" + apiclient.EscapePath(name) + action
}

func registryRequest(opts manifest.RegistryOptions) (url.Values, http.Header, error) {
	q := url.Values{}
	query.SetOptionalBool(q, "tlsVerify", opts.TLSVerify)

	headers := http.Header{}
	auth, err := registryauth.Encode(opts.Auth)
	if err != nil {
		return nil, nil, err
	}
	if auth != "" {
		headers.Set(registryauth.HeaderName, auth)
	}
	return q, headers, nil
}
