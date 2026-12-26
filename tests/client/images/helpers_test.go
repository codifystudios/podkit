package images_test

import (
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/client/images"
)

type streamTransport struct{ body io.ReadCloser }

func (s streamTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: s.body, Request: r}, nil
}

func streamCli(body io.ReadCloser) *client.Client {
	cli, err := client.New(
		client.WithHost("http://localhost"),
		client.WithVersion("6.2.1"),
		client.WithHTTPClient(&http.Client{Transport: streamTransport{body}}),
	)
	if err != nil {
		panic(err)
	}
	return cli
}

func newBuildStream(body io.ReadCloser) *images.BuildStream {
	stream, err := streamCli(body).Images().Build(context.Background(), strings.NewReader("context"), image.BuildOptions{})
	if err != nil {
		panic(err)
	}
	return stream
}

func newPullStream(body io.ReadCloser) *images.PullStream {
	stream, err := streamCli(body).Images().Pull(context.Background(), "localhost/test:latest", image.PullOptions{})
	if err != nil {
		panic(err)
	}
	return stream
}

func newPushStream(body io.ReadCloser) *images.PushStream {
	stream, err := streamCli(body).Images().Push(context.Background(), "test", "localhost/test:latest", image.PushOptions{})
	if err != nil {
		panic(err)
	}
	return stream
}
