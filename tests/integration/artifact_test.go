//go:build integration

package integration_test

import (
	"archive/tar"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/artifact"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/errdefs"
)

func extracted(ctx context.Context, t *testing.T, cli *client.Client, name string) map[string]string {
	t.Helper()

	body, err := cli.Artifacts().Extract(ctx, name, artifact.ExtractOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()

	files := map[string]string{}
	tr := tar.NewReader(body)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			return files
		}
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		files[header.Name] = string(data)
	}
}

func TestArtifacts(t *testing.T) {
	ctx, cli := newClient(t)
	registry := startRegistry(ctx, t, cli)
	name := registry + "/podkit/" + randName(t) + ":v1"
	t.Cleanup(func() {
		_, err := cli.Artifacts().RemoveMany(context.Background(), []string{name}, artifact.RemoveOptions{Ignore: true})
		if err != nil {
			t.Errorf("remove artifact: %v", err)
		}
	})

	first, err := cli.Artifacts().Add(ctx, name, "first.txt", strings.NewReader("one"), artifact.AddOptions{
		Annotations: map[string]string{"io.podkit.test": "yes"}, ArtifactMIMEType: "application/vnd.podkit.test",
	})
	if err != nil || !strings.HasPrefix(first, "sha256:") {
		t.Fatalf("add = %q, error = %v", first, err)
	}
	local := filepath.Join(t.TempDir(), "second")
	if err := os.WriteFile(local, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	digest, err := cli.Artifacts().AddLocal(ctx, name, "second.txt", local, artifact.AddOptions{Append: true})
	if err != nil {
		t.Fatal(err)
	}

	a, err := cli.Artifacts().Inspect(ctx, name)
	if err != nil || a.Digest != digest || a.Name != name || len(a.Manifest.Layers) != 2 || a.Manifest.ArtifactType != "application/vnd.podkit.test" {
		t.Errorf("artifact = %+v, error = %v", a, err)
	}
	list, err := cli.Artifacts().List(ctx)
	found := false
	for _, item := range list {
		found = found || item.Name == name && (item.Digest == digest || !atLeast(t, cli, 6, 1))
	}
	if err != nil || !found {
		t.Errorf("list = %+v, error = %v", list, err)
	}
	files := extracted(ctx, t, cli, name)
	if files["first.txt"] != "one" || files["second.txt"] != "two" {
		t.Errorf("files = %v", files)
	}

	insecure := false
	options := artifact.RegistryOptions{TLSVerify: &insecure}
	if pushed, err := cli.Artifacts().Push(ctx, name, options); err != nil || pushed != digest {
		t.Fatalf("push = %q, error = %v", pushed, err)
	}
	if removed, err := cli.Artifacts().Remove(ctx, name); err != nil || len(removed) != 1 {
		t.Fatalf("remove = %v, error = %v", removed, err)
	}
	if _, err := cli.Artifacts().Inspect(ctx, name); !errdefs.IsNotFound(err) {
		t.Errorf("inspect removed = %v", err)
	}
	if pulled, err := cli.Artifacts().Pull(ctx, name, options); err != nil || pulled != digest {
		t.Fatalf("pull = %q, error = %v", pulled, err)
	}
	if files := extracted(ctx, t, cli, name); files["second.txt"] != "two" {
		t.Errorf("pulled files = %v", files)
	}
}
