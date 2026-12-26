//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/volume"
	"github.com/codifystudios/podkit/client"
)

func newVol(ctx context.Context, t *testing.T, cli *client.Client, name, label string) {
	t.Helper()

	if _, err := cli.Volumes().Create(ctx, volume.CreateOptions{
		Name:   name,
		Labels: map[string]string{"io.podkit.test": label},
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		exists, err := cli.Volumes().Exists(cleanupCtx, name)
		if err == nil && exists {
			err = cli.Volumes().Remove(cleanupCtx, name, volume.RemoveOptions{})
		}
		if err != nil {
			t.Errorf("remove volume %s: %v", name, err)
		}
	})
}

func TestVolumePersistenceAndTransfer(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	name := randName(t)
	copyName := name + "-copy"
	newVol(ctx, t, cli, name, name)

	mounted := func(volumeName, script string) container.CreateSpec {
		return container.CreateSpec{
			Command: []string{"sh", "-c", script},
			Volumes: []container.NamedVolume{{Name: volumeName, Dest: "/data"}},
		}
	}

	writer := newCtr(ctx, t, cli, mounted(name, "echo persisted > /data/file"))
	if err := cli.Containers().Start(ctx, writer); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Containers().Wait(ctx, writer, container.WaitOptions{
		Conditions: []container.WaitCondition{container.WaitConditionExited},
	}); err != nil {
		t.Fatal(err)
	}
	rmCtr(t, cli, writer)

	if code := run(ctx, t, cli, mounted(name, "grep -qx persisted /data/file")); code != 0 {
		t.Fatalf("data did not survive the container, exit code %d", code)
	}

	stream, err := cli.Volumes().Export(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := io.ReadAll(stream)
	stream.Close()
	if err != nil {
		t.Fatal(err)
	}

	newVol(ctx, t, cli, copyName, name)
	if err := cli.Volumes().Import(ctx, copyName, bytes.NewReader(archive)); err != nil {
		t.Fatal(err)
	}
	if code := run(ctx, t, cli, mounted(copyName, "grep -qx persisted /data/file")); code != 0 {
		t.Errorf("imported volume lacks the data, exit code %d", code)
	}
}

func TestVolumeRenameAndPrune(t *testing.T) {
	ctx, cli := newClient(t)
	if !atLeast(t, cli, 6, 1) {
		t.Skip("renaming volumes needs Podman 6.1")
	}

	name := randName(t)
	renamed := name + "-renamed"
	newVol(ctx, t, cli, name, name)

	if err := cli.Volumes().Rename(ctx, name, renamed); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Volumes().Inspect(ctx, renamed); err != nil {
		t.Fatal(err)
	}

	own := filters.Args{"label": {"io.podkit.test=" + name}, "all": {"true"}}

	dry, err := cli.Volumes().Prune(ctx, volume.PruneOptions{DryRun: true, Filters: own})
	if err != nil {
		t.Fatal(err)
	}
	if len(dry) != 1 || dry[0].ID != renamed {
		t.Fatalf("dry run selected %+v, want only %s", dry, renamed)
	}

	if _, err := cli.Volumes().Prune(ctx, volume.PruneOptions{Confirm: true, Filters: own}); err != nil {
		t.Fatal(err)
	}
	exists, err := cli.Volumes().Exists(ctx, renamed)
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Error("volume was not pruned")
	}
}
