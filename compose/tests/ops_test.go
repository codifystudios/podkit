//go:build integration

package compose_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/compose"
)

type buffer struct {
	sync.Mutex
	strings.Builder
}

func (b *buffer) Write(p []byte) (int, error) {
	b.Lock()
	defer b.Unlock()
	return b.Builder.Write(p)
}

func TestOperations(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, `
services:
  app:
    image: busybox:1.37
    command: sh -c 'echo started; echo oops >&2; exec sleep 300'
    environment: {GREETING: hello}
    stop_grace_period: 1s
  other: {image: "busybox:1.37", command: sleep 300, stop_grace_period: 1s, depends_on: [app]}
`, nil)
	e.up(t, p, compose.UpOptions{})

	var logs buffer
	if err := e.engine.Logs(e.ctx, e.name, compose.LogsOptions{Services: []string{"app"}}, &logs); err != nil {
		t.Fatal(err)
	}
	prefix := e.name + "-app-1 | "
	if got := logs.String(); !strings.Contains(got, prefix+"started\n") || !strings.Contains(got, prefix+"oops\n") {
		t.Errorf("logs = %q", got)
	}

	var out, errOut buffer
	code, err := e.engine.Exec(e.ctx, e.name, "app", compose.ExecOptions{
		Command: []string{"sh", "-c", "echo $GREETING $EXTRA; cat; echo bad >&2; exit 3"},
		Env:     []string{"EXTRA=there"},
		IO:      compose.IO{Stdin: strings.NewReader("piped\n"), Stdout: &out, Stderr: &errOut},
	})
	if err != nil || code != 3 || out.String() != "hello there\npiped\n" || errOut.String() != "bad\n" {
		t.Errorf("exec = %d, %v, %q, %q", code, err, out.String(), errOut.String())
	}

	out = buffer{}
	code, _, err = e.engine.Run(e.ctx, p, "other", compose.RunOptions{
		Command: []string{"sh", "-c", "cat; nslookup app 2>&1 | grep -c app.dns.podman; exit 4"},
		IO:      compose.IO{Stdin: strings.NewReader("in\n"), Stdout: &out},
	})
	if err != nil || code != 4 || !strings.HasPrefix(out.String(), "in\n") || strings.Contains(out.String(), "\n0\n") {
		t.Errorf("run = %d, %v, %q", code, err, out.String())
	}

	list, err := e.engine.Containers(e.ctx, e.name, compose.ListOptions{})
	if err != nil || len(list) != 2 || list[0].Service != "app" || list[0].State != "running" {
		t.Fatalf("containers = %+v, %v", list, err)
	}

	for _, step := range []struct {
		want []string
		run  func() (compose.Report, error)
	}{
		{[]string{"other-1 stopped", "app-1 stopped"}, func() (compose.Report, error) { return e.engine.Stop(e.ctx, e.name, compose.StopOptions{}) }},
		{[]string{"app-1 started", "other-1 started"}, func() (compose.Report, error) { return e.engine.Start(e.ctx, e.name, compose.StartOptions{}) }},
		{[]string{"app-1 restarted"}, func() (compose.Report, error) {
			return e.engine.Restart(e.ctx, e.name, compose.RestartOptions{Services: []string{"app"}})
		}},
		{nil, func() (compose.Report, error) { return e.engine.Remove(e.ctx, e.name, compose.RemoveOptions{}) }},
		{[]string{"other-1 removed"}, func() (compose.Report, error) {
			return e.engine.Remove(e.ctx, e.name, compose.RemoveOptions{Stop: true, Services: []string{"other"}})
		}},
		{[]string{"app-2 created", "app-2 started"}, func() (compose.Report, error) { return e.engine.Scale(e.ctx, p, "app", 2, compose.UpOptions{}) }},
	} {
		report, err := step.run()
		want := []string{}
		for _, w := range step.want {
			want = append(want, "container "+e.name+"-"+w)
		}
		if got := changes(report); err != nil || !slices.Equal(append([]string{}, got...), want) {
			t.Errorf("got %v, %v, want %v", got, err, want)
		}
	}

	config, err := p.Config()
	if err != nil || !strings.Contains(string(config), "stop_grace_period: 1s") {
		t.Errorf("config = %s, %v", config, err)
	}
}

const settings = `
services:
  app:
    build:
      context: ./ctx
      args: {NAME: built}
      secrets: [token]
    command: sh -c 'ls -A /ctx > /tmp/out; cat /arg /used >> /tmp/out; mv /tmp/out /tmp/seen; exec sleep 300'
    hostname: box
    user: "0:0"
    working_dir: /srv
    init: true
    stop_signal: SIGINT
    stop_grace_period: 2s
    restart: on-failure:2
    read_only: true
    tmpfs: [/tmp]
    cap_drop: [ALL]
    cap_add: [NET_BIND_SERVICE]
    security_opt: [no-new-privileges:true]
    sysctls: {net.ipv4.ip_unprivileged_port_start: "80"}
    ulimits: {nofile: {soft: 111, hard: 222}}
    mem_limit: 64m
    pids_limit: 50
    shm_size: 8m
    extra_hosts: ["host.test:10.1.2.3"]
    labels: {custom: yes}
    logging: {driver: k8s-file, options: {max-size: 1m}}
    volumes: ["./made:/made", "./ctx:/from:ro"]
    healthcheck: {test: [CMD, "true"], interval: 5s}
secrets: {token: {content: s3cret}}
`

func TestSettings(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, settings, nil)
	for name, content := range map[string]string{
		"ctx/Containerfile": "FROM docker.io/library/busybox:1.37\nARG NAME\nRUN echo $NAME > /arg\n" +
			"RUN --mount=type=secret,id=token cat /run/secrets/token > /used\nCOPY . /ctx\n",
		"ctx/.containerignore": "Containerfile\nskip\n*.log\n!keep.log\ndeep/**/x\n",
		"ctx/kept":             "1", "ctx/skip/file": "1", "ctx/a.log": "1", "ctx/keep.log": "1", "ctx/deep/a/b/x": "1",
	} {
		path := filepath.Join(e.dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e.up(t, p, compose.UpOptions{})

	got := e.read(t, "app-1", "/tmp/seen")
	for _, want := range []string{"kept\n", "keep.log\n", "built\n", "s3cret"} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q: %q", want, got)
		}
	}
	for _, gone := range []string{"Containerfile\n", "skip", "a.log", ".podkit"} {
		if strings.Contains(got, gone) {
			t.Errorf("output has %q: %q", gone, got)
		}
	}
	if _, err := os.Stat(filepath.Join(e.dir, "made")); err != nil {
		t.Error(err)
	}

	info, err := e.cli.Containers().Inspect(e.ctx, e.name+"-app-1", container.InspectOptions{})
	if err != nil {
		t.Fatal(err)
	}
	host, config := info.HostConfig, info.Config
	summary := strings.Join([]string{
		config.Hostname, config.User, config.WorkingDir, config.Labels["custom"], host.RestartPolicy.Name,
		strconv.FormatInt(host.Memory, 10), strconv.FormatInt(host.PidsLimit, 10), strconv.FormatInt(host.ShmSize, 10),
		strconv.FormatBool(host.ReadonlyRootfs), strconv.FormatUint(uint64(config.StopTimeout), 10),
	}, " ")
	if want := "box 0:0 /srv yes on-failure 67108864 50 8388608 true 2"; summary != want {
		t.Errorf("inspect = %q, want %q", summary, want)
	}

	again := e.up(t, p, compose.UpOptions{})
	if len(again) != 0 {
		t.Errorf("second run = %v", again)
	}
}
