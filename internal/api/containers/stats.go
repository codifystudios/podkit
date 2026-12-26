package containers

import (
	"context"
	"fmt"
	"net/url"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/pkg/stream"
)

// Stats opens a stream of native container statistics.
// The caller must close the returned stream.
func (c *Client) Stats(
	ctx context.Context,
	opts container.StatsOptions,
) (*stream.Stats, error) {
	if opts.Interval < 0 {
		return nil, fmt.Errorf(
			"stats interval must not be negative",
		)
	}

	q := url.Values{}

	query.SetBool(q, "all", opts.All)
	query.SetBool(q, "stream", opts.Stream)
	query.SetStrings(q, "containers", opts.Containers)

	if opts.Interval > 0 {
		query.SetInt(q, "interval", opts.Interval)
	}

	resp, err := c.backend.Get(
		ctx,
		"/libpod/containers/stats",
		q,
	)
	if err != nil {
		return nil, err
	}

	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return stream.NewStats(resp.Body), nil
}
