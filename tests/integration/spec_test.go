//go:build integration

package integration_test

import (
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/pkg/stdcopy"
)

func TestContainerSettings(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	yes, signal, score := true, 10, 500
	shm := int64(32 << 20)
	id := newCtr(ctx, t, cli, container.CreateSpec{
		Command: []string{"sh", "-c", "grep podkit-host /etc/hosts; cat /etc/resolv.conf; ulimit -n; " +
			"cat /proc/sys/net/ipv4/ip_unprivileged_port_start; echo $$; umask; id -G; df /dev/shm | tail -1; ls /dev/fuse"},
		Init:        &yes,
		StopSignal:  &signal,
		Umask:       "0027",
		ShmSize:     &shm,
		OOMScoreAdj: &score,
		Groups:      []string{"1234"},
		HostAdd:     []string{"podkit-host:10.1.2.3"},
		DNSServers:  []string{"10.9.8.7"},
		DNSSearch:   []string{"podkit.test"},
		Sysctl:      map[string]string{"net.ipv4.ip_unprivileged_port_start": "80"},
		Rlimits:     []container.Rlimit{{Type: "nofile", Soft: 321, Hard: 321}},
		Devices:     []container.Device{{Path: "/dev/fuse"}},
		Log:         &container.LogSpec{Driver: "k8s-file", Size: 1 << 20},
		Expose:      map[uint16]string{8080: "tcp"},
		NetNS:       &container.Namespace{Mode: "bridge"},
		IpcNS:       &container.Namespace{Mode: "private"},
	})

	info, err := cli.Containers().Inspect(ctx, id, container.InspectOptions{})
	if err != nil || info.HostConfig.OOMScoreAdj != 500 || info.HostConfig.ShmSize != shm {
		t.Errorf("inspect = %+v, %v", info.HostConfig, err)
	}
	if err := cli.Containers().Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Containers().Wait(ctx, id, container.WaitOptions{}); err != nil {
		t.Fatal(err)
	}
	logs, err := cli.Containers().Logs(ctx, id, container.LogsOptions{Stdout: true, Stderr: true})
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	var out strings.Builder
	if _, err := stdcopy.StdCopy(&out, io.Discard, logs); err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(out.String())
	for _, want := range []string{"podkit-host", "10.9.8.7", "podkit.test", "321", "80", "0027", "1234", "32768", "/dev/fuse"} {
		if !slices.Contains(words, want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestStopTimeout(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	// sleep ignores the signal as PID 1, so only the timeout ends it.
	id := newCtr(ctx, t, cli, container.CreateSpec{Command: []string{"sleep", "300"}})
	if err := cli.Containers().Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	timeout := uint(1)
	start := time.Now()
	if err := cli.Containers().Stop(ctx, id, container.StopOptions{Timeout: &timeout}); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("stop took %s", took)
	}
}

func TestContainerQueries(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	id := newCtr(ctx, t, cli, container.CreateSpec{Command: []string{"echo", "hello"}})
	if err := cli.Containers().Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Containers().Wait(ctx, id, container.WaitOptions{}); err != nil {
		t.Fatal(err)
	}

	stream, err := cli.Containers().Logs(ctx, id, container.LogsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	var out strings.Builder
	if _, err := stdcopy.StdCopy(&out, &out, stream); err != nil || !strings.Contains(out.String(), "hello") {
		t.Errorf("logs = %q, %v", out.String(), err)
	}

	info, err := cli.Containers().Inspect(ctx, id, container.InspectOptions{Size: true})
	if err != nil || info.SizeRootFs == 0 {
		t.Errorf("size = %d, %v", info.SizeRootFs, err)
	}
	if ok, err := cli.Containers().Exists(ctx, id, container.ExistsOptions{External: true}); err != nil || !ok {
		t.Errorf("exists = %v, %v", ok, err)
	}
}
