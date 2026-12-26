package client_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/client"
)

const maxErrorBodySize = 64 * 1024

func TestCheckResponseSuccess(t *testing.T) {
	cli, body := respond(t, http.StatusOK, "archive")

	stream, err := cli.Containers().Export(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	if body.closed {
		t.Error("successful response body was closed")
	}
}

func TestCheckResponseError(t *testing.T) {
	cli, body := respond(t, http.StatusNotFound, `{"message":"container not found"}`)

	_, err := cli.Containers().Inspect(context.Background(), "test", container.InspectOptions{})

	var apiErr *client.APIError

	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}

	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("unexpected status: %d", apiErr.StatusCode)
	}

	if apiErr.Message != "container not found" {
		t.Errorf("unexpected message: %q", apiErr.Message)
	}

	if !body.closed {
		t.Error("error response body was not closed")
	}
}

func TestCheckResponseBodyLimit(t *testing.T) {
	cli, body := respond(t, http.StatusInternalServerError, strings.Repeat("x", maxErrorBodySize*2))

	_, err := cli.Containers().Inspect(context.Background(), "test", container.InspectOptions{})

	var apiErr *client.APIError

	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}

	if got := len(apiErr.Body); got != maxErrorBodySize {
		t.Errorf("body size = %d, want %d", got, maxErrorBodySize)
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}

func TestDecodeResponse(t *testing.T) {
	cli, body := respond(t, http.StatusOK, `{"Id":"abc123"}`)

	result, err := cli.Containers().Inspect(context.Background(), "test", container.InspectOptions{})
	if err != nil {
		t.Fatal(err)
	}

	if result.ID != "abc123" {
		t.Errorf("unexpected ID: %q", result.ID)
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}

func TestDecodeResponseInvalidJSON(t *testing.T) {
	cli, body := respond(t, http.StatusOK, "invalid JSON")

	if _, err := cli.Containers().Inspect(context.Background(), "test", container.InspectOptions{}); err == nil {
		t.Fatal("expected decoding error")
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}

func TestDecodeResponseNoContent(t *testing.T) {
	cli, body := respond(t, http.StatusNoContent, "")

	if _, err := cli.Containers().Inspect(context.Background(), "test", container.InspectOptions{}); err != nil {
		t.Fatal(err)
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}

func TestCloseResponse(t *testing.T) {
	cli, body := respond(t, http.StatusOK, "response content")

	if err := cli.Containers().Start(context.Background(), "test"); err != nil {
		t.Fatal(err)
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}
