//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/pod"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/errdefs"
	"github.com/codifystudios/podkit/pkg/stdcopy"
)

func newPod(ctx context.Context, t *testing.T, cli *client.Client, spec pod.CreateSpec) string {
	t.Helper()

	id, err := cli.Pods().Create(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		ok, err := cli.Pods().Exists(ctx, id)
		if err == nil && ok {
			timeout := uint(1)
			_, err = cli.Pods().Remove(ctx, id, pod.RemoveOptions{Force: true, Timeout: &timeout})
		}
		if err != nil {
			t.Errorf("remove pod %s: %v", id, err)
		}
	})
	return id
}

func member(ctx context.Context, t *testing.T, cli *client.Client, podID string, command ...string) string {
	t.Helper()

	created, err := cli.Containers().Create(ctx, container.CreateSpec{Image: busybox, Pod: podID, Command: command})
	if err != nil {
		t.Fatal(err)
	}
	return created.ID
}

func wantState(ctx context.Context, t *testing.T, cli *client.Client, id, want string) {
	t.Helper()

	d, err := cli.Pods().Inspect(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if d.State != want {
		t.Errorf("pod state = %q, want %q", d.State, want)
	}
}

func TestPodLifecycle(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)
	name := randName(t)

	memory := int64(256 << 20)
	shares := uint64(512)
	id := newPod(ctx, t, cli, pod.CreateSpec{
		Name:             name,
		Labels:           map[string]string{"io.podkit.test": name},
		SharedNamespaces: []string{"ipc", "net", "uts"},
		PortMappings:     []container.PortMapping{{ContainerPort: 8080, HostPort: 38471}},
		ResourceLimits: &container.ResourceLimits{
			CPU:    &container.CPUResources{Shares: &shares},
			Memory: &container.MemoryResources{Limit: &memory},
		},
	})
	server := member(ctx, t, cli, id, "sh", "-c", "mkdir /tmp/w; echo from-pod > /tmp/w/f; exec httpd -f -p 8080 -h /tmp/w")
	probe := member(ctx, t, cli, id, "sh", "-c", "sleep 2; wget -qO- http://127.0.0.1:8080/f; while true; do sleep 1; done")

	f := filters.New()
	f.Add("label", "io.podkit.test="+name)
	list, err := cli.Pods().List(ctx, pod.ListOptions{Filters: f})
	if err != nil || len(list) != 1 || list[0].ID != id || len(list[0].Containers) != 3 {
		t.Errorf("list = %+v, error = %v", list, err)
	}

	if err := cli.Pods().Start(ctx, name); err != nil {
		t.Fatal(err)
	}
	if err := cli.Pods().Start(ctx, name); !errdefs.IsNotModified(err) {
		t.Errorf("second start = %v", err)
	}
	d, err := cli.Pods().Inspect(ctx, name)
	if err != nil || d.State != "Running" || d.InfraContainerID == "" || d.NumContainers != 3 ||
		d.MemoryLimit != uint64(memory) || !slices.Contains(d.SharedNamespaces, "net") || d.InfraConfig == nil || len(d.InfraConfig.PortBindings["8080/tcp"]) != 1 {
		t.Errorf("details = %+v, infra = %+v, error = %v", d, d.InfraConfig, err)
	}

	time.Sleep(3 * time.Second)
	if out := logText(ctx, t, cli, probe); out != "from-pod\n" {
		t.Errorf("request over localhost = %q", out)
	}

	top, err := cli.Pods().Top(ctx, id, pod.TopOptions{})
	if err != nil || len(top.Titles) == 0 || len(top.Processes) < 2 {
		t.Errorf("top = %+v, error = %v", top, err)
	}
	selected, err := cli.Pods().Top(ctx, id, pod.TopOptions{Descriptors: []string{"pid", "args"}})
	if err != nil || len(selected.Titles) != 2 {
		t.Errorf("selected columns = %+v, error = %v", selected, err)
	}
	procs, err := cli.Pods().TopStream(ctx, id, pod.TopOptions{Delay: 1})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := procs.Next(); err != nil {
			t.Error(err)
		}
	}
	procs.Close()

	usage, err := cli.Pods().Stats(ctx, pod.StatsOptions{Pods: []string{id}})
	if err != nil || len(usage) < 2 || usage[0].MemUsage == "" || usage[0].CID == "" {
		t.Errorf("stats = %+v, error = %v", usage, err)
	}
	stream, err := cli.Pods().StatsStream(ctx, pod.StatsOptions{Pods: []string{id}, Delay: 1})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := stream.Next(); err != nil {
			t.Error(err)
		}
	}
	stream.Close()

	if err := cli.Pods().Pause(ctx, id); err != nil {
		t.Fatal(err)
	}
	wantState(ctx, t, cli, id, "Paused")
	if err := cli.Pods().Unpause(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := cli.Pods().Restart(ctx, id); err != nil {
		t.Fatal(err)
	}
	wantState(ctx, t, cli, id, "Running")
	if err := cli.Pods().Kill(ctx, id, pod.KillOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := cli.Pods().Kill(ctx, id, pod.KillOptions{}); !errdefs.IsConflict(err) {
		t.Errorf("kill of stopped pod = %v", err)
	}
	if err := cli.Pods().Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	second := uint(1)
	if err := cli.Pods().Stop(ctx, id, pod.StopOptions{Timeout: &second}); err != nil {
		t.Fatal(err)
	}

	report, err := cli.Pods().Remove(ctx, id, pod.RemoveOptions{Force: true})
	if err != nil || report.ID != id || !slices.Contains(report.Containers, server) || len(report.Containers) != 3 {
		t.Errorf("remove = %+v, error = %v", report, err)
	}
	if ok, err := cli.Pods().Exists(ctx, id); err != nil || ok {
		t.Errorf("exists = %v, error = %v", ok, err)
	}
}

func TestPodPartialFailureAndDefaults(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	id := newPod(ctx, t, cli, pod.CreateSpec{Name: randName(t)})
	member(ctx, t, cli, id, "/no/such/command")
	err := cli.Pods().Start(ctx, id)
	t.Logf("start: %v", err)
	if !errdefs.IsConflict(err) {
		t.Errorf("start = %v, want conflict", err)
	}
	d, err := cli.Pods().Inspect(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("default shared namespaces: %v", d.SharedNamespaces)
}

// Prune cannot be filtered and may remove other pods, so it must be requested.
func TestPodPrune(t *testing.T) {
	if os.Getenv("PODKIT_IT_PRUNE") == "" {
		t.Skip("set PODKIT_IT_PRUNE=1 to prune all stopped pods")
	}
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	existing, err := cli.Pods().List(ctx, pod.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(existing) > 0 {
		t.Skipf("%d pods exist; pruning could remove them", len(existing))
	}

	id := newPod(ctx, t, cli, pod.CreateSpec{Name: randName(t)})
	reports, err := cli.Pods().Prune(ctx, pod.PruneOptions{Confirm: true})
	if err != nil || len(reports) != 0 {
		t.Errorf("prune of a new pod = %+v, error = %v", reports, err)
	}
	if err := cli.Pods().Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := cli.Pods().Kill(ctx, id, pod.KillOptions{}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Second)
	reports, err = cli.Pods().Prune(ctx, pod.PruneOptions{Confirm: true})
	if err != nil || len(reports) != 1 || reports[0].ID != id {
		t.Errorf("prune = %+v, error = %v", reports, err)
	}
}

func logText(ctx context.Context, t *testing.T, cli *client.Client, id string) string {
	t.Helper()

	logs, err := cli.Containers().Logs(ctx, id, container.LogsOptions{Stdout: true})
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()

	var out bytes.Buffer
	if _, err := stdcopy.StdCopy(&out, io.Discard, logs); err != nil {
		t.Fatal(err)
	}
	return out.String()
}
