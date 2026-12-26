// Package hijack upgrades a request to a two-way stream.
package hijack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/pkg/hijack"
)

// Open sends a POST request that upgrades to a raw stream.
// The connection is closed when ctx is canceled.
func Open(ctx context.Context, b apiclient.Backend, path string, q url.Values, body any) (*hijack.Conn, error) {
	headers := http.Header{}
	headers.Set("Connection", "Upgrade")
	headers.Set("Upgrade", "tcp")

	var r io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode request body: %w", err)
		}
		r = bytes.NewReader(data)
		headers.Set("Content-Type", "application/json")
	}

	resp, err := b.DoRequest(ctx, http.MethodPost, path, q, r, headers, true)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		if err := b.CheckResponse(resp); err != nil {
			return nil, err
		}
		resp.Body.Close()
		return nil, fmt.Errorf("connection not upgraded (status %d); an exec session without Attach options is started detached", resp.StatusCode)
	}

	rwc, ok := resp.Body.(io.ReadWriteCloser)
	if !ok {
		resp.Body.Close()
		return nil, errors.New("HTTP client does not expose the upgraded connection; do not set a Timeout on it")
	}

	stop := context.AfterFunc(ctx, func() { _ = rwc.Close() })
	return hijack.New(rwc, stop), nil
}
