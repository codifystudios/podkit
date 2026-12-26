//go:build integration

package integration_test

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/api/version"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/errdefs"
)

func newClient(t *testing.T) (context.Context, *client.Client) {
	t.Helper()

	if host := os.Getenv("CONTAINER_HOST"); host != "" && !strings.HasPrefix(host, "unix://") {
		t.Fatalf("refusing non-local Podman endpoint %q", host)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)

	cli, err := client.New(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })

	if !strings.HasPrefix(cli.Host(), "unix://") {
		t.Fatalf("refusing non-local Podman endpoint %q", cli.Host())
	}
	if _, err := cli.Ping(ctx); err != nil {
		t.Fatalf("Podman is not reachable: %v", err)
	}
	if err := cli.NegotiateAPIVersion(ctx); err != nil {
		t.Fatal(err)
	}

	return ctx, cli
}

func randName(t *testing.T) string {
	t.Helper()

	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return "podkit-it-" + hex.EncodeToString(b)
}

func buildImage(ctx context.Context, t *testing.T, cli *client.Client, reference string) string {
	t.Helper()

	var archive bytes.Buffer
	tw := tar.NewWriter(&archive)
	files := map[string]string{
		"Containerfile": "FROM scratch\nCOPY payload.txt /payload.txt\nENV PODKIT=1\nLABEL io.podkit.integration=true\n",
		"payload.txt":   reference + "\n",
	}
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}

	layers := false
	stream, err := cli.Images().Build(ctx, &archive, image.BuildOptions{
		Containerfile: "Containerfile",
		Tags:          []string{reference},
		Layers:        &layers,
		PullPolicy:    image.PullPolicyNever,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	for {
		if _, err := stream.Next(); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
	}

	id := strings.TrimPrefix(stream.ImageID(), "sha256:")
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if _, err := cli.Images().Remove(cleanupCtx, id, image.RemoveOptions{}); err != nil && !errdefs.IsNotFound(err) {
			t.Errorf("remove fixture image %s: %v", id, err)
		}
	})

	return id
}

func checkImages(ctx context.Context, t *testing.T, cli *client.Client) {
	t.Helper()

	snapshot := func(ctx context.Context) []string {
		images, err := cli.Images().List(ctx, image.ListOptions{All: true})
		if err != nil {
			t.Errorf("list images: %v", err)
			return nil
		}
		var result []string
		for _, img := range images {
			tags := slices.Clone(img.RepoTags)
			slices.Sort(tags)
			result = append(result, img.ID+" "+strings.Join(tags, ","))
		}
		slices.Sort(result)
		return result
	}

	before := snapshot(ctx)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if after := snapshot(cleanupCtx); !slices.Equal(before, after) {
			t.Errorf("image inventory changed:\nbefore: %v\nafter:  %v", before, after)
		}
	})
}

// atLeast reports whether the server is at least major.minor.
func atLeast(t *testing.T, cli *client.Client, major, minor uint64) bool {
	t.Helper()

	v, err := version.Parse(cli.ClientVersion())
	if err != nil {
		t.Fatal(err)
	}
	return v.Major > major || v.Major == major && v.Minor >= minor
}
