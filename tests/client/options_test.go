package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/codifystudios/podkit/client"
)

func TestWithHost(t *testing.T) {
	host := "unix:///tmp/podman.sock"

	cli, err := client.New(client.WithHost(host))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.Host(); got != host {
		t.Errorf("Host() = %q, want %q", got, host)
	}
}

func TestWithVersion(t *testing.T) {
	cli, err := client.New(client.WithVersion("v6.2.1"))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.ClientVersion(); got != "6.2.1" {
		t.Errorf("ClientVersion() = %q, want 6.2.1", got)
	}
}

func TestWithHTTPClient(t *testing.T) {
	calls := 0
	cli := stub(t, func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: http.NoBody, Request: r}, nil
	})

	if _, err := cli.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}

	if calls != 1 {
		t.Errorf("custom HTTP client calls = %d, want 1", calls)
	}
}

func TestWithAPIVersionNegotiation(t *testing.T) {
	pings := 0
	cli, err := client.New(
		client.WithAPIVersionNegotiation(),
		client.WithHTTPClient(&http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
			header := http.Header{}
			if r.URL.Path == "/_ping" {
				pings++
				header.Set("Libpod-API-Version", "6.2.1")
			}
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: http.NoBody, Request: r}, nil
		})}),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if err := cli.Containers().Start(context.Background(), "test"); err != nil {
		t.Fatal(err)
	}

	if pings != 1 {
		t.Error("API version negotiation is disabled")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("CONTAINER_HOST", "unix:///tmp/podman.sock")
	t.Setenv("PODMAN_API_VERSION", "6.2.1")

	cli, err := client.New(client.FromEnv)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	if got := cli.Host(); got != "unix:///tmp/podman.sock" {
		t.Errorf("unexpected host: %q", got)
	}

	if got := cli.ClientVersion(); got != "6.2.1" {
		t.Errorf("unexpected version: %q", got)
	}
}

func TestInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		opt  client.Option
	}{
		{"empty host", client.WithHost("")},
		{"empty version", client.WithVersion("")},
		{"nil HTTP client", client.WithHTTPClient(nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.New(tt.opt)
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestWithInvalidVersion(t *testing.T) {
	tests := []string{
		"invalid",
		"6.2",
		"6.2.1.0",
		"-6.2.1",
	}

	for _, value := range tests {
		t.Run(value, func(t *testing.T) {
			if _, err := client.New(client.WithVersion(value)); err == nil {
				t.Errorf("expected an error for %q", value)
			}
		})
	}
}
