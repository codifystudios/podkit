//go:build integration

package integration_test

import (
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/pkg/workflow"
)

func TestWorkflow(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	var out, errOut strings.Builder
	name := randName(t)
	code, err := workflow.Run(ctx, cli, container.CreateSpec{
		Name: name, Image: busybox, Command: []string{"sh", "-c", "echo out; echo err >&2; exit 7"},
	}, workflow.RunOptions{Stdout: &out, Stderr: &errOut})
	if err != nil || code != 7 || out.String() != "out\n" || errOut.String() != "err\n" {
		t.Errorf("run = %d, %v, %q, %q", code, err, out.String(), errOut.String())
	}
	if ok, err := cli.Containers().Exists(ctx, name, container.ExistsOptions{}); err != nil || ok {
		t.Errorf("container left behind: %v, %v", ok, err)
	}

	// A container that cannot start does not stay.
	_, err = workflow.Start(ctx, cli, container.CreateSpec{
		Name: name, Image: busybox, Command: []string{"/no/such/command"},
	}, image.PullOptions{})
	if ok, _ := cli.Containers().Exists(ctx, name, container.ExistsOptions{}); err == nil || ok {
		t.Errorf("start = %v, exists = %v", err, ok)
	}

	id, err := workflow.Start(ctx, cli, container.CreateSpec{
		Name: name, Image: busybox, Command: []string{"sleep", "60"},
	}, image.PullOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cleanup := uint(1)
	defer cli.Containers().Remove(ctx, id, container.RemoveOptions{Force: true, Timeout: &cleanup})
	if info, err := cli.Containers().Inspect(ctx, id, container.InspectOptions{}); err != nil || !info.State.Running {
		t.Errorf("inspect = %+v, %v", info.State, err)
	}
}
