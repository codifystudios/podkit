package stream

import (
	"errors"
	"fmt"
	"io"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/pkg/jsonstream"
)

// ErrIncompletePull indicates that a pull stream ended without a result.
var ErrIncompletePull = errors.New(
	"image pull ended without a completion report",
)

// PullError represents an error reported within an image pull stream.
type PullError struct {
	Message string
}

// Error returns the pull failure message.
func (e *PullError) Error() string {
	return "image pull: " + e.Message
}

// Pull provides incremental access to image pull reports.
// A Pull must be closed by its caller.
// Concurrent calls to Next are not supported.
type Pull struct {
	body     io.ReadCloser
	decoder  *jsonstream.Decoder[image.PullReport]
	complete bool
	terminal error
}

func NewPull(body io.ReadCloser) *Pull {
	return &Pull{
		body:    body,
		decoder: jsonstream.NewDecoder[image.PullReport](body),
	}
}

// Next returns the next image pull report.
// A report containing a pull failure is returned together with a PullError.
// io.EOF indicates that a completed pull stream has ended.
func (s *Pull) Next() (image.PullReport, error) {
	if s.terminal != nil {
		return image.PullReport{}, s.terminal
	}

	report, err := s.decoder.Decode()
	if err != nil {
		if errors.Is(err, io.EOF) {
			if !s.complete {
				s.terminal = ErrIncompletePull
				return image.PullReport{}, s.terminal
			}

			s.terminal = io.EOF
			return image.PullReport{}, io.EOF
		}

		s.terminal = fmt.Errorf("read image pull stream: %w", err)
		return image.PullReport{}, s.terminal
	}

	if report.Error != "" {
		s.terminal = &PullError{
			Message: report.Error,
		}

		return report, s.terminal
	}

	if report.Status == image.PullStatusError {
		s.terminal = &PullError{
			Message: "server reported a pull failure",
		}

		return report, s.terminal
	}

	if report.Status == image.PullStatusSuccess ||
		len(report.Images) > 0 ||
		report.ID != "" {
		s.complete = true
	}

	return report, nil
}

// Close releases the underlying HTTP response body.
func (s *Pull) Close() error {
	return s.body.Close()
}
