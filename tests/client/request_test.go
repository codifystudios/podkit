package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
)

func TestBuildURL(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name string
		call func(*client.Client)
		want string
	}{
		{
			name: "versioned endpoint",
			call: func(c *client.Client) { _, _ = c.Containers().Inspect(ctx, "test", container.InspectOptions{}) },
			want: "http://localhost:8080/v5.0.0/libpod/containers/test/json",
		},
		{
			name: "unversioned endpoint",
			call: func(c *client.Client) { _, _ = c.Ping(ctx) },
			want: "http://localhost:8080/_ping",
		},
		{
			name: "query parameters",
			call: func(c *client.Client) { _, _ = c.Images().List(ctx, image.ListOptions{All: true}) },
			want: "http://localhost:8080/v5.0.0/libpod/images/json?all=true",
		},
		{
			name: "escaped query",
			call: func(c *client.Client) {
				_, _ = c.Images().List(ctx, image.ListOptions{Filters: filters.Args{"reference": {"hello world"}}})
			},
			want: "http://localhost:8080/v5.0.0/libpod/images/json?all=false&filters=%7B%22reference%22%3A%5B%22hello+world%22%5D%7D",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			cli := stub(t, func(r *http.Request) (*http.Response, error) {
				got = r.URL.String()
				return &http.Response{StatusCode: http.StatusNoContent, Header: http.Header{}, Body: http.NoBody, Request: r}, nil
			})

			tt.call(cli)

			if got != tt.want {
				t.Errorf("URL = %q, want %q", got, tt.want)
			}
		})
	}
}

func serve(t *testing.T, handler http.HandlerFunc, opts ...client.Option) *client.Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	cli, err := client.New(append([]client.Option{client.WithHost(server.URL)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })

	return cli
}

func TestGet(t *testing.T) {
	cli := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %q", r.Method)
		}

		if r.URL.Path != "/v5.0.0/libpod/containers/json" {
			t.Errorf("unexpected path: %q", r.URL.Path)
		}

		if r.URL.Query().Get("all") != "true" {
			t.Error("missing query parameter")
		}

		if r.Header.Get("Accept") != "application/json" {
			t.Error("missing Accept header")
		}

		w.Write([]byte("[]"))
	}, client.WithVersion("5.0.0"))

	if _, err := cli.Containers().List(context.Background(), container.ListOptions{All: true}); err != nil {
		t.Fatal(err)
	}
}

func TestPost(t *testing.T) {
	cli := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %q", r.Method)
		}

		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("unexpected Content-Type")
		}

		var body container.CreateSpec

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if body.Name != "test-container" {
			t.Errorf("unexpected name: %q", body.Name)
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"Id":"abc123"}`))
	})

	if _, err := cli.Containers().Create(context.Background(), container.CreateSpec{Name: "test-container"}); err != nil {
		t.Fatal(err)
	}
}

func TestDelete(t *testing.T) {
	cli := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("unexpected method: %q", r.Method)
		}

		w.Write([]byte("[]"))
	})

	if _, err := cli.Containers().Remove(context.Background(), "test", container.RemoveOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestRequestCanceled(t *testing.T) {
	cli, err := client.New()
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = cli.Containers().List(ctx, container.ListOptions{})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestRequestAutomaticNegotiation(t *testing.T) {
	var pings atomic.Int32

	cli := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_ping":
			pings.Add(1)
			w.Header().Set("Libpod-API-Version", "5.8.1")

		case "/v5.8.1/libpod/containers/json":
			w.Write([]byte("[]"))

		default:
			t.Errorf("unexpected path: %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}, client.WithAPIVersionNegotiation())

	for i := 0; i < 2; i++ {
		if _, err := cli.Containers().List(context.Background(), container.ListOptions{}); err != nil {
			t.Fatal(err)
		}
	}

	if got := pings.Load(); got != 1 {
		t.Errorf("ping count = %d, want 1", got)
	}

	if got := cli.ClientVersion(); got != "5.8.1" {
		t.Errorf("unexpected version: %q", got)
	}
}

func TestRequestEscapedPath(t *testing.T) {
	const want = "/v5.0.0/libpod/images/docker.io%2Flibrary%2Fnginx:alpine/json"

	cli := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.EscapedPath(); got != want {
			t.Errorf("path = %q, want %q", got, want)
		}

		w.Write([]byte("{}"))
	}, client.WithVersion("5.0.0"))

	if _, err := cli.Images().Inspect(context.Background(), "docker.io/library/nginx:alpine"); err != nil {
		t.Fatal(err)
	}
}
