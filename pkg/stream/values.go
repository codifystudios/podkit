package stream

import (
	"io"

	"github.com/codifystudios/podkit/pkg/jsonstream"
)

// Values reads successive results. Next must not be called concurrently.
type Values[T any] struct {
	body io.ReadCloser
	dec  *jsonstream.Decoder[T]
}

// Next returns the next result, or io.EOF after the last one.
func (s *Values[T]) Next() (T, error) {
	return s.dec.Decode()
}

// Close closes the underlying stream.
func (s *Values[T]) Close() error {
	return s.body.Close()
}

// NewValues reads JSON values from body.
func NewValues[T any](body io.ReadCloser) *Values[T] {
	return &Values[T]{body: body, dec: jsonstream.NewDecoder[T](body)}
}
