package client_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/client/images"
)

func TestLegacyImageStreamErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		incomplete error
	}{
		{
			name: "server_error",
			body: `{"error":"fixture failure"}`,
		},
		{
			name:       "incomplete_build",
			incomplete: images.ErrIncompleteBuild,
		},
		{
			name:       "incomplete_pull",
			incomplete: images.ErrIncompletePull,
		},
		{
			name:       "incomplete_push",
			incomplete: images.ErrIncompletePush,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set(
						"Content-Type",
						"application/json",
					)
					w.WriteHeader(http.StatusOK)
					fmt.Fprint(w, tt.body)
				},
			))
			defer server.Close()

			cli, err := client.New(client.WithHost(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer cli.Close()

			ctx := context.Background()

			if tt.incomplete == nil ||
				tt.incomplete == images.ErrIncompleteBuild {
				t.Run("build", func(t *testing.T) {
					stream, err := cli.Images().Build(
						ctx,
						strings.NewReader("build context"),
						image.BuildOptions{},
					)
					if err != nil {
						t.Fatal(err)
					}
					defer stream.Close()

					_, first := stream.Next()

					if tt.incomplete != nil {
						if !errors.Is(first, images.ErrIncompleteBuild) {
							t.Fatalf("unexpected error: %v", first)
						}
					} else {
						var failure *images.BuildError
						if !errors.As(first, &failure) {
							t.Fatalf("unexpected error type: %T", first)
						}
					}

					_, repeated := stream.Next()

					if first != repeated {
						t.Error("terminal error identity changed")
					}
				})
			}

			if tt.incomplete == nil ||
				tt.incomplete == images.ErrIncompletePull {
				t.Run("pull", func(t *testing.T) {
					stream, err := cli.Images().Pull(
						ctx,
						"busybox:latest",
						image.PullOptions{},
					)
					if err != nil {
						t.Fatal(err)
					}
					defer stream.Close()

					_, first := stream.Next()

					if tt.incomplete != nil {
						if !errors.Is(first, images.ErrIncompletePull) {
							t.Fatalf("unexpected error: %v", first)
						}
					} else {
						var failure *images.PullError
						if !errors.As(first, &failure) {
							t.Fatalf("unexpected error type: %T", first)
						}
					}

					_, repeated := stream.Next()

					if first != repeated {
						t.Error("terminal error identity changed")
					}
				})
			}

			if tt.incomplete == nil ||
				tt.incomplete == images.ErrIncompletePush {
				t.Run("push", func(t *testing.T) {
					stream, err := cli.Images().Push(
						ctx,
						"busybox:latest",
						"localhost:5000/test:latest",
						image.PushOptions{},
					)
					if err != nil {
						t.Fatal(err)
					}
					defer stream.Close()

					_, first := stream.Next()

					if tt.incomplete != nil {
						if !errors.Is(first, images.ErrIncompletePush) {
							t.Fatalf("unexpected error: %v", first)
						}
					} else {
						var failure *images.PushError
						if !errors.As(first, &failure) {
							t.Fatalf("unexpected error type: %T", first)
						}
					}

					_, repeated := stream.Next()

					if first != repeated {
						t.Error("terminal error identity changed")
					}
				})
			}
		})
	}
}
