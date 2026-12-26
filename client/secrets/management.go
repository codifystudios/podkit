package secrets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/codifystudios/podkit/api/types/secret"
	"github.com/codifystudios/podkit/internal/query"
)

func setMap(q url.Values, key string, values map[string]string) error {
	if len(values) == 0 {
		return nil
	}
	data, err := json.Marshal(values)
	if err != nil {
		return fmt.Errorf("encode %s: %w", key, err)
	}
	q.Set(key, string(data))
	return nil
}

// Create stores value as a secret and returns its ID.
func (c *Client) Create(ctx context.Context, name string, value []byte, opts secret.CreateOptions) (string, error) {
	if name == "" {
		return "", errors.New("secret create: name must not be empty")
	}

	q := url.Values{}
	q.Set("name", name)
	query.SetString(q, "driver", opts.Driver)
	if err := setMap(q, "driveropts", opts.DriverOpts); err != nil {
		return "", err
	}
	if err := setMap(q, "labels", opts.Labels); err != nil {
		return "", err
	}
	if opts.Replace {
		query.SetBool(q, "replace", true)
	}
	if opts.Ignore {
		query.SetBool(q, "ignore", true)
	}

	headers := http.Header{}
	headers.Set("Content-Type", "application/octet-stream")

	resp, err := c.backend.DoRequest(ctx, http.MethodPost, "/libpod/secrets/create", q, bytes.NewReader(value), headers, true)
	if err != nil {
		return "", err
	}

	var created struct{ ID string }
	err = c.backend.DecodeResponse(resp, &created)
	return created.ID, err
}

// Remove deletes a secret.
func (c *Client) Remove(ctx context.Context, name string) error {
	resp, err := c.backend.Delete(ctx, secretPath(name, ""), nil)
	if err != nil {
		return err
	}
	return c.backend.CloseResponse(resp)
}
