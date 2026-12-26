package images_test

import (
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/codifystudios/podkit/pkg/stream"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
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

func newBuildStream(body io.ReadCloser) *stream.Build {
	stream, err := streamCli(body).ImageBuild(context.Background(), strings.NewReader("context"), image.BuildOptions{})
	if err != nil {
		panic(err)
	}
	return stream
}

func newPullStream(body io.ReadCloser) *stream.Pull {
	stream, err := streamCli(body).ImagePull(context.Background(), "localhost/test:latest", image.PullOptions{})
	if err != nil {
		panic(err)
	}
	return stream
}

func newPushStream(body io.ReadCloser) *stream.Push {
	stream, err := streamCli(body).ImagePush(context.Background(), "test", "localhost/test:latest", image.PushOptions{})
	if err != nil {
		panic(err)
	}
	return stream
}
