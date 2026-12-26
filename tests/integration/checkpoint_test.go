//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
)

func wantRunning(ctx context.Context, t *testing.T, cli *client.Client, id string, want bool) {
	t.Helper()

	info, err := cli.Containers().Inspect(ctx, id, container.InspectOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if info.State.Running != want {
		t.Fatalf("container %s: want running = %v, state = %+v", id, want, info.State)
	}
}

// Checkpointing needs CRIU and a rootful Podman service.
func TestCheckpointRestore(t *testing.T) {
	ctx, cli := newClient(t)
	info, err := cli.System().Info(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if info.Host.Security.Rootless {
		t.Skip("checkpointing requires a rootful Podman service")
	}
	needBusybox(ctx, t, cli)
	// A single long sleep ends right after a restore, so loop instead.
	id := newCtr(ctx, t, cli, container.CreateSpec{Command: []string{"sh", "-c", "while true; do sleep 1; done"}})
	if err := cli.Containers().Start(ctx, id); err != nil {
		t.Fatal(err)
	}

	report, err := cli.Containers().Checkpoint(ctx, id, container.CheckpointOptions{PrintStats: true})
	if err != nil {
		t.Fatal(err)
	}
	if report.ID != id || report.CheckpointTime == 0 || len(report.CRIUStatistics) == 0 {
		t.Errorf("checkpoint = %+v", report)
	}
	wantRunning(ctx, t, cli, id, false)
	if report, err = cli.Containers().Restore(ctx, id, container.RestoreOptions{}); err != nil || report.ID != id {
		t.Fatalf("restore = %+v, error = %v", report, err)
	}
	time.Sleep(2 * time.Second)
	wantRunning(ctx, t, cli, id, true)

	checkpointImage := "localhost/" + randName(t)
	t.Cleanup(func() {
		if _, err := cli.Images().Remove(context.Background(), checkpointImage, image.RemoveOptions{}); err != nil {
			t.Errorf("remove checkpoint image: %v", err)
		}
	})
	if _, err := cli.Containers().Checkpoint(ctx, id, container.CheckpointOptions{LeaveRunning: true, CreateImage: checkpointImage}); err != nil {
		t.Fatal(err)
	}
	wantRunning(ctx, t, cli, id, true)

	clone := func(report container.CheckpointReport, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { rmCtr(t, cli, report.ID) })
		if report.ID == id || report.ID == "" {
			t.Errorf("restored ID = %q", report.ID)
		}
		wantRunning(ctx, t, cli, report.ID, true)
	}
	clone(cli.Containers().Restore(ctx, checkpointImage, container.RestoreOptions{
		Name: randName(t), IgnoreStaticIP: true, IgnoreStaticMAC: true,
	}))

	body, err := cli.Containers().CheckpointExport(ctx, id, container.CheckpointOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	_, err = io.Copy(&archive, body)
	body.Close()
	if err != nil || archive.Len() == 0 {
		t.Fatalf("export = %d bytes, error = %v", archive.Len(), err)
	}
	clone(cli.Containers().RestoreImport(ctx, &archive, container.RestoreOptions{
		Name: randName(t), IgnoreStaticIP: true, IgnoreStaticMAC: true,
	}))
}
