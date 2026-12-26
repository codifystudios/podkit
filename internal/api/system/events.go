package system

import (
	"context"
	"net/url"

	"github.com/codifystudios/podkit/api/types/events"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/pkg/stream"
)

// Events opens the event stream. Cancel ctx or close the stream to stop it.
func (c *Client) Events(ctx context.Context, opts events.Options) (*stream.Events, error) {
	q := url.Values{}
	query.SetBool(q, "stream", !opts.NoStream)
	query.SetString(q, "since", opts.Since)
	query.SetString(q, "until", opts.Until)
	if err := query.SetFilters(q, opts.Filters); err != nil {
		return nil, err
	}

	resp, err := c.backend.Get(ctx, "/libpod/events", q)
	if err != nil {
		return nil, err
	}
	if err := c.backend.CheckResponse(resp); err != nil {
		return nil, err
	}

	return stream.NewEvents(resp.Body), nil
}
