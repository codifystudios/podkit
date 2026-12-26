package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/codifystudios/podkit/client"
)

func TestNegotiateAPIVersionNewerServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Libpod-API-Version", "7.0.0")
		},
	))
	defer server.Close()

	cli, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if err := cli.NegotiateAPIVersion(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := cli.ClientVersion(); got != client.DefaultAPIVersion {
		t.Errorf("ClientVersion() = %q, want %s", got, client.DefaultAPIVersion)
	}
}

func TestNegotiateAPIVersion(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)

			w.Header().Set("Libpod-API-Version", "5.8.1")
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	cli, err := client.New(
		client.WithHost(server.URL),
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	ctx := context.Background()

	for i := 0; i < 2; i++ {
		if err := cli.NegotiateAPIVersion(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if got := cli.ClientVersion(); got != "5.8.1" {
		t.Errorf("ClientVersion() = %q, want 5.8.1", got)
	}

	if got := requests.Load(); got != 1 {
		t.Errorf("request count = %d, want 1", got)
	}
}

func TestNegotiateManualVersion(t *testing.T) {
	cli, err := client.New(
		client.WithVersion("5.0.0"),
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if err := cli.NegotiateAPIVersion(context.Background()); err != nil {
		t.Fatal(err)
	}

	if got := cli.ClientVersion(); got != "5.0.0" {
		t.Errorf("unexpected version: %q", got)
	}
}

func TestNegotiateMissingVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	cli, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if err := cli.NegotiateAPIVersion(context.Background()); err == nil {
		t.Fatal("expected an error for missing Libpod API version")
	}
}

func TestNegotiateInvalidVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Libpod-API-Version", "invalid")
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	cli, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if err := cli.NegotiateAPIVersion(context.Background()); err == nil {
		t.Fatal("expected an error for invalid API version")
	}

	if got := cli.ClientVersion(); got != client.DefaultAPIVersion {
		t.Errorf("ClientVersion() = %q, want %q", got, client.DefaultAPIVersion)
	}

	if err := cli.NegotiateAPIVersion(context.Background()); err == nil {
		t.Error("failed negotiation was marked as successful")
	}
}
