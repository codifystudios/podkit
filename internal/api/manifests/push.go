package manifests

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/codifystudios/podkit/api/types/manifest"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/pkg/jsonstream"
)

// Push sends a list to a registry and returns the digest.
func (c *Client) Push(ctx context.Context, name, destination string, opts manifest.PushOptions) (string, error) {
	if destination == "" {
		return "", errors.New("manifest push: destination must not be empty")
	}
	if opts.RetryDelay < 0 {
		return "", errors.New("manifest push: retry delay must not be negative")
	}

	q, headers, err := registryRequest(opts.RegistryOptions)
	if err != nil {
		return "", err
	}
	if opts.All {
		query.SetBool(q, "all", true)
	}
	query.SetString(q, "format", string(opts.Format))
	query.SetString(q, "compressionFormat", string(opts.CompressionFormat))
	query.SetOptionalInt(q, "compressionLevel", opts.CompressionLevel)
	query.SetOptionalBool(q, "forceCompressionFormat", opts.ForceCompressionFormat)
	query.SetStrings(q, "addCompression", opts.AddCompression)
	if opts.RemoveSignatures {
		query.SetBool(q, "removeSignatures", true)
	}
	query.SetOptionalUint64(q, "retry", opts.Retry)
	if opts.RetryDelay > 0 {
		query.SetString(q, "retryDelay", opts.RetryDelay.String())
	}
	query.SetBool(q, "quiet", opts.Progress == nil)

	resp, err := c.backend.DoRequest(ctx, http.MethodPost,
		listPath(name, "/registry/"+apiclient.EscapePath(destination)), q, nil, headers, true)
	if err != nil {
		return "", err
	}

	type message struct {
		ID     string `json:"Id"`
		Stream string `json:"stream"`
		Error  string `json:"error"`
	}
	if opts.Progress == nil {
		var m message
		err = c.backend.DecodeResponse(resp, &m)
		return m.ID, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return "", err
	}
	defer resp.Body.Close()

	dec := jsonstream.NewDecoder[message](resp.Body)
	for {
		m, err := dec.Decode()
		switch {
		case errors.Is(err, io.EOF):
			return "", errors.New("manifest push: stream ended without a digest")
		case err != nil:
			return "", fmt.Errorf("read manifest push stream: %w", err)
		case m.Error != "":
			return "", fmt.Errorf("manifest push: %s", m.Error)
		case m.ID != "":
			return m.ID, nil
		}
		if _, err := io.WriteString(opts.Progress, m.Stream); err != nil {
			return "", err
		}
	}
}
