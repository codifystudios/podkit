//go:build integration

package integration_test

import (
	"archive/tar"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/client/images"
)

func tarOf(t *testing.T, files map[string]string) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	for name, content := range files {
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf
}

func finish(t *testing.T, stream *images.BuildStream, err error) string {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	for {
		if _, err := stream.Next(); err == io.EOF {
			return stream.ImageID()
		} else if err != nil {
			t.Fatal(err)
		}
	}
}

func removeImages(t *testing.T, cli *client.Client, references ...string) {
	t.Helper()

	t.Cleanup(func() {
		_, err := cli.Images().RemoveMany(context.Background(), references, image.RemoveManyOptions{Ignore: true})
		if err != nil {
			t.Error(err)
		}
	})
}

func TestImageImportAndQueries(t *testing.T) {
	ctx, cli := newClient(t)
	checkImages(ctx, t, cli)

	name := "localhost/" + randName(t) + ":v1"
	removeImages(t, cli, name)
	id, err := cli.Images().Import(ctx, tarOf(t, map[string]string{"hello": "world"}), image.ImportOptions{
		Reference: name, Changes: []string{"CMD /hello"}, Message: "podkit",
	})
	if err != nil || id == "" {
		t.Fatalf("Import() = %q, %v", id, err)
	}

	tree, err := cli.Images().Tree(ctx, name, image.TreeOptions{})
	if err != nil || !strings.Contains(tree, name) {
		t.Errorf("Tree() = %q, %v", tree, err)
	}
	changes, err := cli.Images().Changes(ctx, name, image.ChangesOptions{})
	if err != nil || !slices.ContainsFunc(changes, func(c container.Change) bool { return c.Path == "/hello" }) {
		t.Errorf("Changes() = %v, %v", changes, err)
	}
	names, err := cli.Images().Resolve(ctx, "docker.io/library/busybox")
	if err != nil || !slices.Contains(names, "docker.io/library/busybox:latest") {
		t.Errorf("Resolve() = %v, %v", names, err)
	}

	report, err := cli.Images().RemoveMany(ctx, []string{name}, image.RemoveManyOptions{})
	if err != nil || len(report.Deleted) == 0 {
		t.Errorf("RemoveMany() = %+v, %v", report, err)
	}
	if _, err := cli.Images().RemoveMany(ctx, []string{name}, image.RemoveManyOptions{}); err == nil {
		t.Error("removing a missing image succeeded")
	}
}

// Needs network access to a registry.
func TestImageSearch(t *testing.T) {
	ctx, cli := newClient(t)

	results, err := cli.Images().Search(ctx, "docker.io/library/busybox", image.SearchOptions{Limit: 3})
	if err != nil {
		t.Skipf("registry search unavailable: %v", err)
	}
	if len(results) == 0 || results[0].Name == "" {
		t.Errorf("results = %+v", results)
	}
}

func TestBuildSettings(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)
	checkImages(ctx, t, cli)

	containerfile := "FROM " + busybox + "\nRUN --mount=type=secret,id=token cat /run/secrets/token > /token\n" +
		"COPY --from=deps extra /extra\n"
	name := "localhost/" + randName(t) + ":v1"
	removeImages(t, cli, name)

	options := image.BuildOptions{
		Tags: []string{name},
		BuildSettings: image.BuildSettings{
			Secrets: []string{"id=token,src=token"}, Env: []string{"PODKIT=1"},
			Annotations: []string{"io.podkit.test=yes"}, Memory: 256 << 20, Ulimits: []string{"nofile=512:512"},
			NetworkMode: "NetworkDisabled",
		},
	}
	if atLeast(t, cli, 5, 6) {
		options.Contexts = map[string]image.BuildContext{"deps": {Archive: tarOf(t, map[string]string{"extra": "e"})}}
		stream, err := cli.Images().Build(ctx, tarOf(t, map[string]string{"Containerfile": containerfile, "token": "s3"}), options)
		finish(t, stream, err)
		info, err := cli.Images().Inspect(ctx, name)
		if err != nil || !slices.Contains(info.Config.Env, "PODKIT=1") {
			t.Errorf("env = %v, %v", info.Config.Env, err)
		}
	}
}

// The server reads the directory, so it must see the test's files.
func TestBuildAndLoadLocal(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)
	checkImages(ctx, t, cli)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Containerfile"), []byte("FROM "+busybox+"\nLABEL io.podkit.test=local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	name := "localhost/" + randName(t) + ":v1"
	removeImages(t, cli, name)
	stream, err := cli.Images().BuildLocal(ctx, dir, image.BuildOptions{Tags: []string{name}, Containerfile: filepath.Join(dir, "Containerfile")})
	finish(t, stream, err)

	saved, err := cli.Images().Save(ctx, name, image.SaveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	archive := filepath.Join(dir, "image.tar")
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := io.Copy(file, saved); err != nil {
		t.Fatal(err)
	}
	report, err := cli.Images().LoadLocal(ctx, archive)
	if err != nil || len(report.Names) == 0 {
		t.Errorf("LoadLocal() = %+v, %v", report, err)
	}
}
