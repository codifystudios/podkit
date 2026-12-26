//go:build integration

package integration_test

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/api/types/registry"
	"github.com/codifystudios/podkit/client"
)

// bcrypt hash of "podkit-test-password", for the throwaway registry.
const htpasswd = "podkit:$2b$05$m461JZDzGJusEIZYOzBtF.Mtf7tmzReJ3a9/DaH7UKDBn2ZoecP86\n"

func startAuthRegistry(ctx context.Context, t *testing.T, cli *client.Client) string {
	t.Helper()

	if !hasImage(ctx, t, cli, registryImage) {
		t.Skipf("%s is not available locally; run: podman pull %s", registryImage, registryImage)
	}

	const port = 38473
	address := "127.0.0.1:" + strconv.Itoa(port)
	created, err := cli.Containers().Create(ctx, container.CreateSpec{
		Image: registryImage,
		Env: map[string]string{
			"REGISTRY_HTTP_ADDR":           address,
			"REGISTRY_AUTH":                "htpasswd",
			"REGISTRY_AUTH_HTPASSWD_REALM": "podkit",
			"REGISTRY_AUTH_HTPASSWD_PATH":  "/htpasswd",
		},
		NetNS:  &container.Namespace{Mode: "host"},
		Mounts: []container.MountSpec{{Type: "tmpfs", Destination: "/var/lib/registry"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rmCtr(t, cli, created.ID) })
	if err := cli.Containers().CopyTo(ctx, created.ID, "/", tarOf(t, map[string]string{"htpasswd": htpasswd}), container.CopyOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := cli.Containers().Start(ctx, created.ID); err != nil {
		t.Fatal(err)
	}

	probe := http.Client{Timeout: time.Second}
	for range 50 {
		resp, err := probe.Get("http://" + address + "/v2/")
		if err == nil {
			resp.Body.Close()
			return address
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("registry did not answer")
	return ""
}

func drain(next func() error) error {
	for {
		if err := next(); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
	}
}

func TestRegistryAuth(t *testing.T) {
	ctx, cli := newClient(t)
	checkImages(ctx, t, cli)
	address := startAuthRegistry(ctx, t, cli)
	id, name := importImage(ctx, t, cli)
	target := address + "/podkit/" + randName(t) + ":v1"
	insecure := false
	good := &registry.AuthConfig{Username: "podkit", Password: "podkit-test-password"}
	bad := &registry.AuthConfig{Username: "podkit", Password: "wrong"}

	push := func(auth *registry.AuthConfig) error {
		stream, err := cli.Images().Push(ctx, name, target, image.PushOptions{Auth: auth, TLSVerify: &insecure})
		if err != nil {
			return err
		}
		defer stream.Close()
		return drain(func() error { _, err := stream.Next(); return err })
	}
	pull := func(auth *registry.AuthConfig) error {
		stream, err := cli.Images().Pull(ctx, target, image.PullOptions{Auth: auth, TLSVerify: &insecure})
		if err != nil {
			return err
		}
		defer stream.Close()
		return drain(func() error { _, err := stream.Next(); return err })
	}

	for _, auth := range []*registry.AuthConfig{nil, bad} {
		if push(auth) == nil {
			t.Errorf("push with %+v succeeded", auth)
		}
	}
	if err := push(good); err != nil {
		t.Fatal(err)
	}

	force := true
	if _, err := cli.Images().Remove(ctx, id, image.RemoveOptions{Force: &force}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ignore := true
		_, _ = cli.Images().Remove(context.Background(), target, image.RemoveOptions{Ignore: &ignore})
	})

	if pull(bad) == nil {
		t.Error("pull with a wrong password succeeded")
	}
	if err := pull(good); err != nil {
		t.Fatal(err)
	}
	info, err := cli.Images().Inspect(ctx, target)
	if err != nil || info.ID != id {
		t.Errorf("pulled ID = %q, want %q, %v", info.ID, id, err)
	}

	// The build pulls its base image with the given credentials.
	if _, err := cli.Images().Remove(ctx, target, image.RemoveOptions{}); err != nil {
		t.Fatal(err)
	}
	built := "localhost/" + randName(t) + ":v1"
	removeImages(t, cli, built)
	options := image.BuildOptions{Tags: []string{built}, TLSVerify: &insecure, PullPolicy: image.PullPolicyAlways}
	build := func() error {
		stream, err := cli.Images().Build(ctx, tarOf(t, map[string]string{"Containerfile": "FROM " + target + "\n"}), options)
		if err != nil {
			return err
		}
		defer stream.Close()
		return drain(func() error { _, err := stream.Next(); return err })
	}
	if build() == nil {
		t.Error("build without credentials succeeded")
	}
	options.AuthConfigs = registry.AuthConfigs{address: *good}
	if err := build(); err != nil {
		t.Fatal(err)
	}
}
