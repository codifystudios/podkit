package client_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
)

type removeImageTestTransport func(*http.Request) (*http.Response, error)

func (f removeImageTestTransport) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	return f(req)
}

func TestRemoveImageResponseBodyClosure(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		body         string
		wantError    bool
		wantAPIError bool
	}{
		{
			name:   "successful removal",
			status: http.StatusOK,
			body: `{
				"Deleted":["abc123"],
				"ExitCode":0,
				"Errors":[]
			}`,
		},
		{
			name:         "API error",
			status:       http.StatusConflict,
			body:         `{"message":"image is in use"}`,
			wantError:    true,
			wantAPIError: true,
		},
		{
			name:      "invalid JSON",
			status:    http.StatusOK,
			body:      "invalid JSON",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, body := newTestResponse(
				tt.status,
				tt.body,
			)

			requests := 0

			httpClient := &http.Client{
				Transport: removeImageTestTransport(
					func(req *http.Request) (*http.Response, error) {
						requests++

						if req.Method != http.MethodDelete {
							t.Errorf(
								"method = %q, want DELETE",
								req.Method,
							)
						}

						resp.Request = req

						return resp, nil
					},
				),
			}

			c, err := client.New(
				client.WithHost("http://localhost"),
				client.WithVersion("5.0.0"),
				client.WithHTTPClient(httpClient),
			)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			report, err := c.Images().Remove(
				context.Background(),
				"abc123",
				image.RemoveOptions{},
			)

			if (err != nil) != tt.wantError {
				t.Errorf(
					"error = %v, want error = %t",
					err,
					tt.wantError,
				)
			}

			var apiErr *client.APIError

			if got := errors.As(err, &apiErr); got != tt.wantAPIError {
				t.Errorf(
					"APIError = %t, want %t",
					got,
					tt.wantAPIError,
				)
			}

			if tt.wantError {
				if !reflect.DeepEqual(report, image.RemoveReport{}) {
					t.Errorf("expected zero report: %#v", report)
				}
			} else {
				want := image.RemoveReport{
					Deleted: []string{"abc123"},
					Errors:  []string{},
				}

				if !reflect.DeepEqual(report, want) {
					t.Errorf(
						"report = %#v, want %#v",
						report,
						want,
					)
				}
			}

			if !body.closed {
				t.Error("response body was not closed")
			}

			if requests != 1 {
				t.Errorf("requests = %d, want 1", requests)
			}
		})
	}
}
