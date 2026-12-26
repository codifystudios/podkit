package client_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/client"
)

func TestNewAPIError(t *testing.T) {
	body := []byte(`{
		"message": "container not found",
		"cause": "no such container"
	}`)

	err := newAPIError(t, http.StatusNotFound, body)

	if err.StatusCode != http.StatusNotFound {
		t.Errorf("unexpected status code: %d", err.StatusCode)
	}

	if err.Method != http.MethodGet {
		t.Errorf("unexpected method: %q", err.Method)
	}

	if err.Path != "/v5.0.0/libpod/containers/test/json" {
		t.Errorf("unexpected path: %q", err.Path)
	}

	if err.Message != "container not found" {
		t.Errorf("unexpected message: %q", err.Message)
	}

	if err.Cause != "no such container" {
		t.Errorf("unexpected cause: %q", err.Cause)
	}
}

func TestAPIErrorError(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "message and cause",
			body: `{"message":"not found","cause":"missing container"}`,
			want: "GET /test: status 404: not found: missing container",
		},
		{
			name: "message only",
			body: `{"message":"not found"}`,
			want: "GET /test: status 404: not found",
		},
		{
			name: "duplicate cause",
			body: `{"message":"not found","cause":"not found"}`,
			want: "GET /test: status 404: not found",
		},
		{
			name: "plain text",
			body: "not found",
			want: "GET /test: status 404: not found",
		},
		{
			name: "empty body",
			body: "",
			want: "GET /test: status 404",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := newAPIError(t, http.StatusNotFound, []byte(tt.body))
			err.Path = "/test"

			if got := err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAPIErrorHTTPStatusCode(t *testing.T) {
	err := &client.APIError{
		StatusCode: http.StatusConflict,
	}

	if got := err.HTTPStatusCode(); got != http.StatusConflict {
		t.Errorf("HTTPStatusCode() = %d, want %d",
			got, http.StatusConflict)
	}
}

func newAPIError(t *testing.T, status int, body []byte) *client.APIError {
	t.Helper()

	cli, _ := respond(t, status, string(body))

	_, err := cli.Containers().Inspect(context.Background(), "test", container.InspectOptions{})

	var apiErr *client.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}

	return apiErr
}
