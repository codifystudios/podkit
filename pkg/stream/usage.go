package stream

import (
	"encoding/json"
	"io"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/pkg/jsonstream"
)

// Usage reads usage samples of a single container.
// Next must not be called concurrently.
type Usage struct {
	body io.ReadCloser
	dec  *jsonstream.Decoder[json.RawMessage]
}

// Next returns the next sample, or io.EOF after the last one.
func (s *Usage) Next() (container.Usage, error) {
	var usage container.Usage
	raw, err := s.dec.Decode()
	if err != nil {
		return usage, err
	}
	err = json.Unmarshal(raw, &usage)
	return usage, err
}

// Close closes the underlying stream.
func (s *Usage) Close() error {
	return s.body.Close()
}

// NewUsage reads usage samples from body.
func NewUsage(body io.ReadCloser) *Usage {
	return &Usage{body: body, dec: jsonstream.NewDecoder[json.RawMessage](body)}
}
