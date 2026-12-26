package stream

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/pkg/jsonstream"
)

// Stats reads sequential container statistics reports.
// Next must not be called concurrently.
type Stats struct {
	body    io.ReadCloser
	decoder *jsonstream.Decoder[statsMessage]
}

// statsMessage also carries the error, which Next returns.
type statsMessage struct {
	Error json.RawMessage
	container.StatsReport
}

// Next reads the next statistics report.
// It returns io.EOF when the stream is exhausted.
func (s *Stats) Next() (container.StatsReport, error) {
	message, err := s.decoder.Decode()
	if err != nil {
		return container.StatsReport{}, err
	}

	if err := statsReportError(message.Error); err != nil {
		return message.StatsReport, err
	}

	return message.StatsReport, nil
}

// Close closes the underlying statistics stream.
func (s *Stats) Close() error {
	return s.body.Close()
}

func statsReportError(raw json.RawMessage) error {
	raw = bytes.TrimSpace(raw)

	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}

	var message string

	if err := json.Unmarshal(raw, &message); err == nil {
		if message == "" {
			return nil
		}

		return fmt.Errorf("container stats: %s", message)
	}

	return fmt.Errorf("container stats: %s", raw)
}

// NewStats reads statistics reports from body.
func NewStats(body io.ReadCloser) *Stats {
	return &Stats{body: body, decoder: jsonstream.NewDecoder[statsMessage](body)}
}
