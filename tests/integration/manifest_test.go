//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/manifest"
	"github.com/codifystudios/podkit/client"
)

const registryImage = "docker.io/library/registry:2"

// startRegistry runs a throwaway registry whose data stays in memory.
func startRegistry(ctx context.Context, t *testing.T, cli *client.Client) string {
	t.Helper()

	exists, err := cli.Images().Exists(ctx, registryImage)
	if err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Skipf("%s is not available locally; run: podman pull %s", registryImage, registryImage)
	}

	const port = 38472
	created, err := cli.Containers().Create(ctx, container.CreateSpec{
		Image:  registryImage,
		Env:    map[string]string{"REGISTRY_HTTP_ADDR": "127.0.0.1:" + strconv.Itoa(port)},
		NetNS:  &container.Namespace{Mode: "host"},
		Mounts: []container.MountSpec{{Type: "tmpfs", Destination: "/var/lib/registry"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rmCtr(t, cli, created.ID) })
	if err := cli.Containers().Start(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	address := "127.0.0.1:" + strconv.Itoa(port)
	probe := http.Client{Timeout: time.Second}
	for range 50 {
		resp, err := probe.Get("http://" + address + "/v2/")
		if err == nil {
			resp.Body.Close()
			return address
		}
		time.Sleep(100 * time.Millisecond)
	}
	logs, err := cli.Containers().Logs(ctx, created.ID, container.LogsOptions{Stdout: true, Stderr: true})
	if err == nil {
		defer logs.Close()
		output, _ := io.ReadAll(logs)
		t.Logf("registry: %q", output)
	}
	t.Fatal("registry did not answer")
	return ""
}

func TestManifests(t *testing.T) {
	ctx, cli := newClient(t)
	checkImages(ctx, t, cli)
	needBusybox(ctx, t, cli)

	first := "localhost/" + randName(t) + ":v1"
	second := "localhost/" + randName(t) + ":v1"
	buildImage(ctx, t, cli, first)
	buildImage(ctx, t, cli, second)

	name := "localhost/" + randName(t) + ":list"
	if _, err := cli.Manifests().Create(ctx, name, manifest.CreateOptions{
		Images:      []string{"containers-storage:" + first},
		Annotations: map[string]string{"io.podkit.test": "yes"},
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := cli.Manifests().Remove(context.Background(), name, manifest.RemoveOptions{Ignore: true}); err != nil {
			t.Errorf("remove manifest %s: %v", name, err)
		}
	})

	if ok, err := cli.Manifests().Exists(ctx, name); err != nil || !ok {
		t.Fatalf("exists = %v, error = %v", ok, err)
	}
	added, err := cli.Manifests().Add(ctx, name, []string{"containers-storage:" + second}, manifest.AddOptions{
		Overrides: manifest.Overrides{Arch: "arm64", OS: "linux", Variant: "v8"},
	})
	if err != nil || added.ID == "" || len(added.Images) != 1 {
		t.Fatalf("add = %+v, error = %v", added, err)
	}

	list, err := cli.Manifests().Inspect(ctx, name, manifest.RegistryOptions{})
	if err != nil || len(list.Manifests) != 2 {
		t.Fatalf("list = %+v, error = %v", list, err)
	}
	arm := slices.IndexFunc(list.Manifests, func(d manifest.Descriptor) bool { return d.Platform.Architecture == "arm64" })
	if arm < 0 || list.Manifests[arm].Platform.Variant != "v8" {
		t.Fatalf("platforms = %+v", list.Manifests)
	}
	digest := list.Manifests[arm].Digest

	if _, err := cli.Manifests().Annotate(ctx, name, []string{digest}, manifest.Overrides{
		OSVersion: "42", Annotations: map[string]string{"io.podkit.entry": "1"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Manifests().Annotate(ctx, name, nil, manifest.Overrides{
		IndexAnnotations: map[string]string{"io.podkit.index": "1"},
	}); err != nil {
		t.Fatal(err)
	}
	list, err = cli.Manifests().Inspect(ctx, name, manifest.RegistryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	arm = slices.IndexFunc(list.Manifests, func(d manifest.Descriptor) bool { return d.Digest == digest })
	if list.Manifests[arm].Platform.OSVersion != "42" || list.Manifests[arm].Annotations["io.podkit.entry"] != "1" || list.Annotations["io.podkit.index"] != "1" || list.Annotations["io.podkit.test"] != "yes" {
		t.Errorf("annotated list = %+v", list)
	}

	registry := startRegistry(ctx, t, cli)
	insecure := false
	options := manifest.RegistryOptions{TLSVerify: &insecure}
	destination := registry + "/podkit/list:v1"
	var progress bytes.Buffer
	pushed, err := cli.Manifests().Push(ctx, name, destination, manifest.PushOptions{
		RegistryOptions: options, All: true, Progress: &progress,
	})
	if err != nil || !strings.HasPrefix(pushed, "sha256:") || progress.Len() == 0 {
		t.Fatalf("push = %q, progress = %d bytes, error = %v", pushed, progress.Len(), err)
	}
	if quiet, err := cli.Manifests().Push(ctx, name, destination, manifest.PushOptions{RegistryOptions: options, All: true}); err != nil || quiet != pushed {
		t.Errorf("quiet push = %q, error = %v", quiet, err)
	}
	remote, err := cli.Manifests().Inspect(ctx, destination, options)
	if err != nil || len(remote.Manifests) != 2 {
		t.Errorf("remote list = %+v, error = %v", remote, err)
	}

	artifact, err := cli.Manifests().AddArtifact(ctx, name,
		[]manifest.File{{Name: "note.txt", Content: strings.NewReader("podkit")}},
		manifest.ArtifactOptions{Overrides: manifest.Overrides{Arch: "amd64", OS: "linux"}})
	if err != nil || len(artifact.Files) != 1 {
		t.Errorf("artifact = %+v, error = %v", artifact, err)
	}
	if list, err := cli.Manifests().Inspect(ctx, name, manifest.RegistryOptions{}); err != nil || len(list.Manifests) != 3 {
		t.Errorf("list with artifact = %+v, error = %v", list, err)
	}

	removed, err := cli.Manifests().RemoveImages(ctx, name, []string{digest})
	if err != nil || len(removed.Images) != 1 {
		t.Errorf("remove = %+v, error = %v", removed, err)
	}
	_, err = cli.Manifests().RemoveImages(ctx, name, []string{digest})
	t.Logf("removing twice: %v", err)
	if err == nil {
		t.Error("removing a missing digest succeeded")
	}

	report, err := cli.Manifests().Remove(ctx, name, manifest.RemoveOptions{})
	if err != nil || len(report.Deleted)+len(report.Untagged) == 0 {
		t.Errorf("delete = %+v, error = %v", report, err)
	}
}
