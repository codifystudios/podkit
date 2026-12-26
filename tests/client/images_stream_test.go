package client_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/pkg/stream"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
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
			incomplete: stream.ErrIncompleteBuild,
		},
		{
			name:       "incomplete_pull",
			incomplete: stream.ErrIncompletePull,
		},
		{
			name:       "incomplete_push",
			incomplete: stream.ErrIncompletePush,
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
				tt.incomplete == stream.ErrIncompleteBuild {
				t.Run("build", func(t *testing.T) {
					s, err := cli.ImageBuild(
						ctx,
						strings.NewReader("build context"),
						image.BuildOptions{},
					)
					if err != nil {
						t.Fatal(err)
					}
					defer s.Close()

					_, first := s.Next()

					if tt.incomplete != nil {
						if !errors.Is(first, stream.ErrIncompleteBuild) {
							t.Fatalf("unexpected error: %v", first)
						}
					} else {
						var failure *stream.BuildError
						if !errors.As(first, &failure) {
							t.Fatalf("unexpected error type: %T", first)
						}
					}

					_, repeated := s.Next()

					if first != repeated {
						t.Error("terminal error identity changed")
					}
				})
			}

			if tt.incomplete == nil ||
				tt.incomplete == stream.ErrIncompletePull {
				t.Run("pull", func(t *testing.T) {
					s, err := cli.ImagePull(
						ctx,
						"busybox:latest",
						image.PullOptions{},
					)
					if err != nil {
						t.Fatal(err)
					}
					defer s.Close()

					_, first := s.Next()

					if tt.incomplete != nil {
						if !errors.Is(first, stream.ErrIncompletePull) {
							t.Fatalf("unexpected error: %v", first)
						}
					} else {
						var failure *stream.PullError
						if !errors.As(first, &failure) {
							t.Fatalf("unexpected error type: %T", first)
						}
					}

					_, repeated := s.Next()

					if first != repeated {
						t.Error("terminal error identity changed")
					}
				})
			}

			if tt.incomplete == nil ||
				tt.incomplete == stream.ErrIncompletePush {
				t.Run("push", func(t *testing.T) {
					s, err := cli.ImagePush(
						ctx,
						"busybox:latest",
						"localhost:5000/test:latest",
						image.PushOptions{},
					)
					if err != nil {
						t.Fatal(err)
					}
					defer s.Close()

					_, first := s.Next()

					if tt.incomplete != nil {
						if !errors.Is(first, stream.ErrIncompletePush) {
							t.Fatalf("unexpected error: %v", first)
						}
					} else {
						var failure *stream.PushError
						if !errors.As(first, &failure) {
							t.Fatalf("unexpected error type: %T", first)
						}
					}

					_, repeated := s.Next()

					if first != repeated {
						t.Error("terminal error identity changed")
					}
				})
			}
		})
	}
}
