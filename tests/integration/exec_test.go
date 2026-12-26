//go:build integration

package integration_test

import (
	"archive/tar"
	"bytes"
	"context"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/exec"
	"github.com/codifystudios/podkit/api/types/filters"
	types "github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/pkg/stdcopy"
)

func startSleeper(ctx context.Context, t *testing.T, cli *client.Client, spec container.CreateSpec) string {
	t.Helper()

	spec.Command = []string{"sleep", "300"}
	id := newCtr(ctx, t, cli, spec)
	if err := cli.Containers().Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func exitCode(ctx context.Context, t *testing.T, cli *client.Client, session string) int {
	t.Helper()

	for {
		s, err := cli.Exec().Inspect(ctx, session)
		if err != nil {
			t.Fatal(err)
		}
		if !s.Running {
			return s.ExitCode
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestExecStreams(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)
	id := startSleeper(ctx, t, cli, container.CreateSpec{})

	session, err := cli.Exec().Create(ctx, id, exec.CreateOptions{
		Cmd:         []string{"sh", "-c", "cat; echo $WHO >&2; exit 7"},
		Env:         []string{"WHO=podkit"},
		AttachStdin: true, AttachStdout: true, AttachStderr: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := cli.Exec().Attach(ctx, session, exec.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if _, err := io.WriteString(conn, "from stdin\n"); err != nil {
		t.Fatal(err)
	}
	if err := conn.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if _, err := stdcopy.StdCopy(&stdout, &stderr, conn); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "from stdin\n" || stderr.String() != "podkit\n" {
		t.Errorf("stdout = %q, stderr = %q", &stdout, &stderr)
	}
	if code := exitCode(ctx, t, cli, session); code != 7 {
		t.Errorf("exit code = %d", code)
	}
	if err := cli.Exec().Remove(ctx, session, exec.RemoveOptions{}); err != nil {
		t.Error(err)
	}
}

func TestExecTerminalAndDetached(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)
	id := startSleeper(ctx, t, cli, container.CreateSpec{})

	session, err := cli.Exec().Create(ctx, id, exec.CreateOptions{
		Cmd: []string{"sh", "-c", "sleep 1; stty size"}, Tty: true, AttachStdout: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := cli.Exec().Attach(ctx, session, exec.StartOptions{Tty: true, Height: 20, Width: 70})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := cli.Exec().Resize(ctx, session, exec.ResizeOptions{Height: 33, Width: 111}); err != nil {
		t.Error(err)
	}
	out, err := io.ReadAll(conn)
	if err != nil || !strings.Contains(string(out), "33 111") {
		t.Errorf("terminal = %q, error = %v", out, err)
	}

	background, err := cli.Exec().Create(ctx, id, exec.CreateOptions{Cmd: []string{"sleep", "60"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := cli.Exec().Start(ctx, background); err != nil {
		t.Fatal(err)
	}
	if s, err := cli.Exec().Inspect(ctx, background); err != nil || !s.Running {
		t.Errorf("session = %+v, error = %v", s, err)
	}
	if err := cli.Exec().Resize(ctx, session, exec.ResizeOptions{Height: 1, Width: 1, IgnoreNotRunning: true}); err != nil {
		t.Errorf("resize of ended session: %v", err)
	}
	if !atLeast(t, cli, 6, 2) {
		t.Skip("killing an exec session needs Podman 6.2")
	}
	if err := cli.Exec().Kill(ctx, background, exec.KillOptions{Signal: "KILL"}); err != nil {
		t.Fatal(err)
	}
	if code := exitCode(ctx, t, cli, background); code != 137 {
		t.Errorf("exit code = %d", code)
	}
}

func TestAttachBeforeStart(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)

	id := newCtr(ctx, t, cli, container.CreateSpec{Command: []string{"echo", "first line"}})
	if err := cli.Containers().Init(ctx, id); err != nil {
		t.Fatal(err)
	}
	conn, err := cli.Containers().Attach(ctx, id, container.AttachOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := cli.Containers().Start(ctx, id); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	if _, err := stdcopy.StdCopy(&stdout, io.Discard, conn); err != nil || stdout.String() != "first line\n" {
		t.Errorf("stdout = %q, error = %v", &stdout, err)
	}
}

func owner(ctx context.Context, t *testing.T, cli *client.Client, id string, chown *bool) string {
	t.Helper()

	var archive bytes.Buffer
	tw := tar.NewWriter(&archive)
	if err := tw.WriteHeader(&tar.Header{Name: "owned", Mode: 0o644, Size: 4, Uid: 1234, Gid: 1234}); err != nil {
		t.Fatal(err)
	}
	tw.Write([]byte("data"))
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := cli.Containers().CopyTo(ctx, id, "/tmp", &archive, container.CopyOptions{Chown: chown}); err != nil {
		t.Fatal(err)
	}

	session, err := cli.Exec().Create(ctx, id, exec.CreateOptions{
		Cmd: []string{"sh", "-c", "stat -c %u /tmp/owned; rm /tmp/owned"}, AttachStdout: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := cli.Exec().Attach(ctx, session, exec.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var out bytes.Buffer
	if _, err := stdcopy.StdCopy(&out, io.Discard, conn); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(out.String())
}

func TestArchiveCommitUsagePrune(t *testing.T) {
	ctx, cli := newClient(t)
	needBusybox(ctx, t, cli)
	label := randName(t)
	id := startSleeper(ctx, t, cli, container.CreateSpec{Labels: map[string]string{"io.podkit.test": label}})

	yes, no := true, false
	t.Logf("owner: unset=%s true=%s false=%s",
		owner(ctx, t, cli, id, nil), owner(ctx, t, cli, id, &yes), owner(ctx, t, cli, id, &no))
	if got := owner(ctx, t, cli, id, &no); got != "1234" {
		t.Errorf("kept owner = %q", got)
	}
	if got := owner(ctx, t, cli, id, &yes); got != "0" {
		t.Errorf("changed owner = %q", got)
	}

	if s, err := cli.Containers().StatPath(ctx, id, "/etc/passwd"); err != nil || s.Name != "passwd" || s.Size == 0 || s.ModTime.IsZero() {
		t.Errorf("stat = %+v, error = %v", s, err)
	}
	if _, err := cli.Containers().StatPath(ctx, id, "/missing"); err == nil {
		t.Error("stat of a missing path succeeded")
	}
	body, err := cli.Containers().CopyFrom(ctx, id, "/etc/passwd")
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(body)
	if h, err := tr.Next(); err != nil || h.Name != "passwd" {
		t.Errorf("entry = %+v, error = %v", h, err)
	}
	body.Close()

	stream, err := cli.Containers().Usage(ctx, id, container.UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	u, err := stream.Next()
	stream.Close()
	if err != nil || u.ID != id || u.MemoryStats.Usage == 0 || u.PidsStats.Current == 0 || u.Read.IsZero() || u.CPUStats.SystemUsage == 0 {
		t.Errorf("usage = %+v, error = %v", u, err)
	}

	stream, err = cli.Containers().Usage(ctx, id, container.UsageOptions{OneShot: true})
	if err != nil {
		t.Fatal(err)
	}
	if u, err := stream.Next(); err != nil || u.MemoryStats.Usage == 0 {
		t.Errorf("one shot = %+v, error = %v", u, err)
	}
	stream.Close()

	repo := "localhost/" + label
	var progress bytes.Buffer
	image, err := cli.Containers().Commit(ctx, id, container.CommitOptions{
		Repository: repo, Tag: "v1", Progress: &progress,
		Config: &container.ImageConfig{Cmd: []string{"from-override"}, Labels: map[string]string{"io.podkit.test": label}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if progress.Len() == 0 {
		t.Error("no commit progress")
	}
	t.Cleanup(func() {
		if _, err := cli.Images().Remove(context.Background(), repo+":v1", types.RemoveOptions{}); err != nil {
			t.Errorf("remove committed image %s: %v", image, err)
		}
	})
	if ok, err := cli.Images().Exists(ctx, repo+":v1"); err != nil || !ok {
		t.Errorf("committed image exists = %v, error = %v", ok, err)
	}
	info, err := cli.Images().Inspect(ctx, repo+":v1")
	if err != nil || info.ID != image || !slices.Equal(info.Config.Cmd, []string{"from-override"}) || info.Config.Labels["io.podkit.test"] != label {
		t.Errorf("committed %q = %+v, error = %v", image, info.Config, err)
	}

	if paths, err := cli.Containers().Mounted(ctx); err != nil || paths == nil {
		t.Errorf("mounted = %v, error = %v", paths, err)
	}
	if path, err := cli.Containers().Mount(ctx, id); err != nil {
		t.Logf("mount: %v", err)
	} else if paths, err := cli.Containers().Mounted(ctx); err != nil || paths[id] != path {
		t.Errorf("mount path = %q, mounted = %q, error = %v", path, paths[id], err)
	}
	if err := cli.Containers().Unmount(ctx, id); err != nil {
		t.Logf("unmount: %v", err)
	}

	timeout := uint(1)
	if err := cli.Containers().Stop(ctx, id, container.StopOptions{Timeout: &timeout}); err != nil {
		t.Fatal(err)
	}
	f := filters.New()
	f.Add("label", "io.podkit.test="+label)
	reports, err := cli.Containers().Prune(ctx, container.PruneOptions{Confirm: true, Filters: f})
	if err != nil || len(reports) != 1 || reports[0].ID != id {
		t.Errorf("prune = %+v, error = %v", reports, err)
	}
}
