package stream

import (
	"io"

	"github.com/codifystudios/podkit/api/types/events"
	"github.com/codifystudios/podkit/pkg/jsonstream"
)

// Events reads events one at a time.
// Next must not be called concurrently.
type Events struct {
	body io.ReadCloser
	dec  *jsonstream.Decoder[events.Event]
}

// Next blocks until the next event arrives.
// It returns io.EOF when the server ends the stream.
func (s *Events) Next() (events.Event, error) {
	return s.dec.Decode()
}

// Close closes the underlying stream.
func (s *Events) Close() error {
	return s.body.Close()
}

// NewEvents reads events from body.
func NewEvents(body io.ReadCloser) *Events {
	return &Events{body: body, dec: jsonstream.NewDecoder[events.Event](body)}
}
