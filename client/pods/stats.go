package pods

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strings"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/pod"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/pkg/jsonstream"
)

// Stream reads successive results. Next must not be called concurrently.
type Stream[T any] struct {
	body io.ReadCloser
	dec  *jsonstream.Decoder[T]
}

// Next returns the next result, or io.EOF after the last one.
func (s *Stream[T]) Next() (T, error) {
	return s.dec.Decode()
}

// Close closes the underlying stream.
func (s *Stream[T]) Close() error {
	return s.body.Close()
}

func open[T any](ctx context.Context, c *Client, path string, q url.Values) (*Stream[T], error) {
	resp, err := c.backend.Get(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}
	return &Stream[T]{body: resp.Body, dec: jsonstream.NewDecoder[T](resp.Body)}, nil
}

func first[T any](s *Stream[T], err error) (T, error) {
	var result T
	if err != nil {
		return result, err
	}
	defer s.Close()

	result, err = s.Next()
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return result, err
}

func (c *Client) top(ctx context.Context, name string, opts pod.TopOptions, stream bool) (*Stream[container.TopResponse], error) {
	q := url.Values{}
	query.SetBool(q, "stream", stream)
	query.SetString(q, "ps_args", strings.Join(opts.Descriptors, ","))
	if stream && opts.Delay > 0 {
		query.SetInt(q, "delay", opts.Delay)
	}
	return open[container.TopResponse](ctx, c, podPath(name, "top"), q)
}

// Top returns the processes running in a pod.
func (c *Client) Top(ctx context.Context, name string, opts pod.TopOptions) (container.TopResponse, error) {
	return first(c.top(ctx, name, opts, false))
}

// TopStream repeats the process listing until it is closed.
func (c *Client) TopStream(ctx context.Context, name string, opts pod.TopOptions) (*Stream[container.TopResponse], error) {
	return c.top(ctx, name, opts, true)
}

func (c *Client) stats(ctx context.Context, opts pod.StatsOptions, stream bool) (*Stream[[]pod.Usage], error) {
	if opts.All && len(opts.Pods) > 0 {
		return nil, errors.New("pod stats: All and Pods exclude each other")
	}

	q := url.Values{}
	query.SetBool(q, "stream", stream)
	query.SetStrings(q, "namesOrIDs", opts.Pods)
	if opts.All {
		query.SetBool(q, "all", true)
	}
	if stream && opts.Delay > 0 {
		query.SetInt(q, "delay", opts.Delay)
	}
	return open[[]pod.Usage](ctx, c, "/libpod/pods/stats", q)
}

// Stats returns one sample of the containers in the selected pods.
func (c *Client) Stats(ctx context.Context, opts pod.StatsOptions) ([]pod.Usage, error) {
	return first(c.stats(ctx, opts, false))
}

// StatsStream samples until it is closed.
func (c *Client) StatsStream(ctx context.Context, opts pod.StatsOptions) (*Stream[[]pod.Usage], error) {
	return c.stats(ctx, opts, true)
}
