package client_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/client"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func stub(t *testing.T, rt roundTripper) *client.Client {
	t.Helper()

	cli, err := client.New(
		client.WithHost("http://localhost:8080"),
		client.WithVersion("5.0.0"),
		client.WithHTTPClient(&http.Client{Transport: rt}),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })

	return cli
}

func respond(t *testing.T, status int, content string) (*client.Client, *trackedBody) {
	t.Helper()

	body := &trackedBody{Reader: strings.NewReader(content)}

	return stub(t, func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: body, Request: r}, nil
	}), body
}

func newTestResponse(status int, content string) (*http.Response, *trackedBody) {
	body := &trackedBody{Reader: strings.NewReader(content)}

	return &http.Response{StatusCode: status, Header: http.Header{}, Body: body}, body
}
