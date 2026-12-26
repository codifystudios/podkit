package containers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/internal/apiclient"
	"github.com/codifystudios/podkit/internal/query"
)

const statHeader = "X-Docker-Container-Path-Stat"

func (c *Client) archive(ctx context.Context, method, id, path string, q url.Values, body io.Reader) (*http.Response, error) {
	if path == "" {
		return nil, errors.New("container archive: path must not be empty")
	}
	q.Set("path", path)

	headers := http.Header{}
	if body != nil {
		headers.Set("Content-Type", "application/x-tar")
	}

	resp, err := c.backend.DoRequest(ctx, method, "/libpod/containers/"+apiclient.EscapePath(id)+"/archive", q, body, headers, true)
	if err != nil {
		return nil, err
	}
	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func pathStat(header string) (container.PathStat, error) {
	var stat container.PathStat
	data, err := base64.URLEncoding.DecodeString(header)
	if err != nil {
		data, err = base64.StdEncoding.DecodeString(header)
	}
	if err == nil {
		err = json.Unmarshal(data, &stat)
	}
	if err != nil {
		return stat, fmt.Errorf("decode path stat: %w", err)
	}
	return stat, nil
}

// StatPath describes a file or directory in a container.
func (c *Client) StatPath(ctx context.Context, id, path string) (container.PathStat, error) {
	resp, err := c.archive(ctx, http.MethodHead, id, path, url.Values{}, nil)
	if err != nil {
		return container.PathStat{}, err
	}
	resp.Body.Close()
	return pathStat(resp.Header.Get(statHeader))
}

// CopyFrom returns a file or directory of a container as a TAR stream.
// The caller must close the returned reader.
func (c *Client) CopyFrom(ctx context.Context, id, path string) (io.ReadCloser, error) {
	resp, err := c.archive(ctx, http.MethodGet, id, path, url.Values{}, nil)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// CopyTo extracts a TAR stream into a directory of a container.
func (c *Client) CopyTo(ctx context.Context, id, path string, archive io.Reader, opts container.CopyOptions) error {
	if archive == nil {
		return errors.New("container copy: archive must not be nil")
	}

	q := url.Values{}
	query.SetOptionalBool(q, "copyUIDGID", opts.Chown)
	if opts.NoOverwriteDirNonDir {
		query.SetBool(q, "noOverwriteDirNonDir", true)
	}
	if len(opts.Rename) > 0 {
		data, err := json.Marshal(opts.Rename)
		if err != nil {
			return fmt.Errorf("encode rename: %w", err)
		}
		q.Set("rename", string(data))
	}

	resp, err := c.archive(ctx, http.MethodPut, id, path, q, archive)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}
