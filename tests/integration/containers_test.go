//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/client"
)

const busybox = "docker.io/library/busybox:1.37"

func needBusybox(ctx context.Context, t *testing.T, cli *client.Client) {
	t.Helper()

	exists, err := cli.Images().Exists(ctx, busybox)
	if err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Skipf("%s is not available locally; run: podman pull %s", busybox, busybox)
	}
}

func newCtr(ctx context.Context, t *testing.T, cli *client.Client, spec container.CreateSpec) string {
	t.Helper()

	spec.Image = busybox
	created, err := cli.Containers().Create(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rmCtr(t, cli, created.ID) })
	return created.ID
}

func rmCtr(t *testing.T, cli *client.Client, id string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	exists, err := cli.Containers().Exists(ctx, id, container.ExistsOptions{})
	if err != nil || !exists {
		if err != nil {
			t.Errorf("check container %s: %v", id, err)
		}
		return
	}
	timeout := uint(1)
	if _, err := cli.Containers().Remove(ctx, id, container.RemoveOptions{Force: true, Timeout: &timeout}); err != nil {
		t.Errorf("remove container %s: %v", id, err)
	}
}

func run(ctx context.Context, t *testing.T, cli *client.Client, spec container.CreateSpec) int32 {
	t.Helper()

	id := newCtr(ctx, t, cli, spec)
	if err := cli.Containers().Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	code, err := cli.Containers().Wait(ctx, id, container.WaitOptions{
		Conditions: []container.WaitCondition{container.WaitConditionExited},
	})
	if err != nil {
		t.Fatal(err)
	}
	return code
}
