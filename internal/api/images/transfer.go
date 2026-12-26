package images

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

// Import creates an image from a filesystem archive, such as a container
// export, and returns its ID. archive is nil when opts.URL is set.
func (c *Client) Import(ctx context.Context, archive io.Reader, opts image.ImportOptions) (string, error) {
	if (archive == nil) == (opts.URL == "") {
		return "", errors.New("image import needs either an archive or a URL")
	}

	q := url.Values{}
	query.SetString(q, "URL", opts.URL)
	query.SetString(q, "reference", opts.Reference)
	query.SetStrings(q, "changes", opts.Changes)
	query.SetString(q, "message", opts.Message)
	query.SetString(q, "OS", opts.OS)
	query.SetString(q, "Architecture", opts.Architecture)
	query.SetString(q, "Variant", opts.Variant)

	headers := http.Header{}
	if archive != nil {
		headers.Set("Content-Type", "application/x-tar")
	}

	resp, err := c.backend.DoRequest(ctx, http.MethodPost, "/libpod/images/import", q, archive, headers, true)
	if err != nil {
		return "", err
	}

	var report struct {
		ID string `json:"Id"`
	}
	if err := c.backend.DecodeResponse(resp, &report); err != nil {
		return "", err
	}
	// Match the bare IDs of the other methods.
	return strings.TrimPrefix(report.ID, "sha256:"), nil
}

// LoadLocal loads an archive that is on the Podman host.
func (c *Client) LoadLocal(ctx context.Context, path string) (image.LoadReport, error) {
	if path == "" {
		return image.LoadReport{}, errors.New("archive path must not be empty")
	}

	resp, err := c.backend.Post(ctx, "/libpod/local/images/load", url.Values{"path": {path}}, nil)
	if err != nil {
		return image.LoadReport{}, err
	}

	var report image.LoadReport
	err = c.backend.DecodeResponse(resp, &report)
	return report, err
}

// Scp copies an image between Podman hosts and returns its name. The server
// connects with its own connections and SSH keys, not those of the client.
func (c *Client) Scp(ctx context.Context, source string, opts image.ScpOptions) (string, error) {
	if source == "" {
		return "", errors.New("image source must not be empty")
	}

	q := url.Values{}
	query.SetString(q, "destination", opts.Destination)
	query.SetString(q, "compressionFormat", string(opts.CompressionFormat))
	query.SetOptionalInt(q, "compressionLevel", opts.CompressionLevel)
	query.SetBool(q, "quiet", opts.Quiet)

	resp, err := c.backend.Post(ctx, "/libpod/images/scp/"+apiclient.EscapePath(source), q, nil)
	if err != nil {
		return "", err
	}

	var report struct {
		ID string `json:"Id"`
	}
	if err := c.backend.DecodeResponse(resp, &report); err != nil {
		return "", err
	}
	return report.ID, nil
}
