package system

import (
	"context"
	"io"
	"net/url"

	"github.com/codifystudios/podkit/api/types/events"
	"github.com/codifystudios/podkit/internal/query"
	"github.com/codifystudios/podkit/pkg/jsonstream"
)

// EventStream reads events one at a time.
// Next must not be called concurrently.
type EventStream struct {
	body io.ReadCloser
	dec  *jsonstream.Decoder[events.Event]
}

// Next blocks until the next event arrives.
// It returns io.EOF when the server ends the stream.
func (s *EventStream) Next() (events.Event, error) {
	return s.dec.Decode()
}

// Close closes the underlying stream.
func (s *EventStream) Close() error {
	return s.body.Close()
}

// Events opens the event stream. Cancel ctx or close the stream to stop it.
func (c *Client) Events(ctx context.Context, opts events.Options) (*EventStream, error) {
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

	return &EventStream{body: resp.Body, dec: jsonstream.NewDecoder[events.Event](resp.Body)}, nil
}
