//go:build integration

package compose_test

import (
	"archive/tar"
	"context"
	"crypto/rand"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/compose"
	"github.com/codifystudios/podkit/compose/loader"
	"github.com/codifystudios/podkit/compose/types"
	"github.com/codifystudios/podkit/errdefs"
)

const busybox = "docker.io/library/busybox:1.37"

type env struct {
	ctx    context.Context
	cli    *client.Client
	engine *compose.Engine
	name   string
	dir    string
}

func newEnv(t *testing.T) *env {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	t.Cleanup(cancel)
	if host := os.Getenv("CONTAINER_HOST"); host != "" && !strings.HasPrefix(host, "unix://") {
		t.Fatalf("refusing non-local Podman endpoint %q", host)
	}
	cli, err := client.New(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := cli.Images().Exists(ctx, busybox); err != nil || !ok {
		t.Skipf("%s is not available locally; run: podman pull %s", busybox, busybox)
	}

	e := &env{ctx: ctx, cli: cli, engine: compose.New(cli), name: "podkit-it-" + strings.ToLower(rand.Text()[:8])}
	t.Cleanup(func() {
		timeout := uint64(1)
		if _, err := e.engine.Down(context.Background(), e.name, compose.DownOptions{Volumes: true, Timeout: &timeout}); err != nil {
			t.Error(err)
		}
		removeImages(t, cli, e.name)
		cli.Close()
	})
	return e
}

// removeImages deletes what the project built, also images that lost their tag.
func removeImages(t *testing.T, cli *client.Client, project string) {
	label := filters.New()
	label.Add("label", compose.LabelProject+"="+project)
	list, err := cli.Images().List(context.Background(), image.ListOptions{Filters: label})
	if err != nil {
		t.Error(err)
	}
	force := true
	for _, built := range list {
		_, err := cli.Images().Remove(context.Background(), built.ID, image.RemoveOptions{Force: &force})
		if err != nil && !errdefs.IsNotFound(err) {
			t.Error(err)
		}
	}
}

func (e *env) project(t *testing.T, content string, vars map[string]string) *types.Project {
	t.Helper()

	if vars == nil {
		vars = map[string]string{}
	}
	e.dir = write(t, map[string]string{"compose.yaml": content, "conf.txt": "configured\n"})
	p, err := loader.Load(loader.Options{Dir: e.dir, Name: e.name, Environment: vars})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (e *env) up(t *testing.T, p *types.Project, opts compose.UpOptions) []string {
	t.Helper()

	timeout := uint64(1)
	opts.Timeout = &timeout
	report, err := e.engine.Up(e.ctx, p, opts)
	if err != nil {
		t.Fatalf("up: %v (%+v)", err, report)
	}
	return changes(report)
}

func changes(r compose.Report) []string {
	var out []string
	for _, c := range r.Changes {
		out = append(out, c.Kind+" "+c.Name+" "+c.Action)
	}
	return out
}

func (e *env) read(t *testing.T, ctr, file string) string {
	t.Helper()

	var last error
	for range 50 {
		archive, err := e.cli.Containers().CopyFrom(e.ctx, e.name+"-"+ctr, file)
		if err == nil {
			reader := tar.NewReader(archive)
			_, err = reader.Next()
			if err == nil {
				data, _ := io.ReadAll(reader)
				archive.Close()
				if len(data) > 0 {
					return string(data)
				}
			} else {
				archive.Close()
			}
		}
		last = err
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("read %s of %s: %v", file, ctr, last)
	return ""
}

const stack = `
services:
  db:
    image: busybox:1.37
    command: sh -c 'sleep 1; touch /tmp/ready; exec sleep 300'
    healthcheck: {test: test -f /tmp/ready, interval: 1s, retries: 20}
  setup:
    image: busybox:1.37
    command: "true"
  web:
    build:
      context: .
      dockerfile_inline: |
        FROM docker.io/library/busybox:1.37
        COPY conf.txt /copied
        ENTRYPOINT ["/bin/false"]
    entrypoint: []
    command:
      - sh
      - -c
      - |
        cat /run/secrets/token /conf /copied > /tmp/out
        nslookup db 2>&1 | grep -q db.dns.podman && echo db >> /tmp/out
        mv /tmp/out /tmp/seen
        echo "$$MARK" >> /cache/marks
        exec sleep 300
    environment: {MARK: "${MARK}"}
    depends_on:
      db: {condition: service_healthy}
      setup: {condition: service_completed_successfully}
    ports: ["127.0.0.1::8080"]
    volumes: [data:/data, /cache]
    secrets: [token]
    configs: [{source: conf, target: /conf}]
  worker:
    image: busybox:1.37
    command: sleep 300
    scale: ${SCALE}
    networks: [default, back]
networks:
  back: {internal: true}
volumes: {data: {}}
secrets: {token: {environment: TOKEN}}
configs: {conf: {file: ./conf.txt}}
`

func TestUpDown(t *testing.T) {
	e := newEnv(t)
	vars := map[string]string{"MARK": "one", "SCALE": "2", "TOKEN": "hidden\n"}

	first := e.up(t, e.project(t, stack, vars), compose.UpOptions{})
	for _, want := range []string{"network " + e.name + "_default created", "volume " + e.name + "_data created",
		"container " + e.name + "-web-1 started", "container " + e.name + "-worker-2 started"} {
		if !slices.Contains(first, want) {
			t.Errorf("missing %q in %v", want, first)
		}
	}
	if got := e.read(t, "web-1", "/tmp/seen"); got != "hidden\nconfigured\nconfigured\ndb\n" {
		t.Errorf("seen = %q", got)
	}

	// Nothing changed, so only the finished task runs again.
	again := e.up(t, e.project(t, stack, vars), compose.UpOptions{})
	if !slices.Equal(again, []string{"container " + e.name + "-setup-1 started"}) {
		t.Errorf("second run = %v", again)
	}

	vars["MARK"], vars["SCALE"] = "two", "1"
	changed := e.up(t, e.project(t, stack, vars), compose.UpOptions{})
	if !slices.Contains(changed, "container "+e.name+"-web-1 recreated") ||
		!slices.Contains(changed, "container "+e.name+"-worker-2 removed") ||
		slices.Contains(changed, "container "+e.name+"-db-1 recreated") {
		t.Errorf("third run = %v", changed)
	}
	e.read(t, "web-1", "/tmp/seen")
	if got := e.read(t, "web-1", "/cache/marks"); got != "one\ntwo\n" {
		t.Errorf("anonymous volume = %q", got)
	}

	timeout := uint64(1)
	report, err := e.engine.Down(e.ctx, e.name, compose.DownOptions{Volumes: true, Timeout: &timeout})
	if err != nil {
		t.Fatal(err)
	}
	removed := changes(report)
	for _, want := range []string{"network " + e.name + "_back removed", "volume " + e.name + "_data removed",
		"secret " + e.name + "_token removed", "secret " + e.name + "_config_conf removed"} {
		if !slices.Contains(removed, want) {
			t.Errorf("missing %q in %v", want, removed)
		}
	}
	// Containers go before what they depend on.
	web := slices.Index(removed, "container "+e.name+"-web-1 removed")
	if db := slices.Index(removed, "container "+e.name+"-db-1 removed"); web < 0 || db < web {
		t.Errorf("order = %v", removed)
	}
}

func TestSharedNamespaceAndFailures(t *testing.T) {
	e := newEnv(t)
	const content = `
services:
  app: {image: "busybox:1.37", command: sleep 300, environment: {V: "${V}"}}
  side: {image: "busybox:1.37", command: sleep 300, network_mode: "service:app", volumes_from: [app]}
`
	e.up(t, e.project(t, content, map[string]string{"V": "1"}), compose.UpOptions{})
	got := e.up(t, e.project(t, content, map[string]string{"V": "2"}), compose.UpOptions{Services: []string{"app"}})
	for _, want := range []string{"container " + e.name + "-app-1 recreated", "container " + e.name + "-side-1 started"} {
		if !slices.Contains(got, want) {
			t.Errorf("missing %q in %v", want, got)
		}
	}

	for name, service := range map[string]string{
		"unhealthy": `{image: "busybox:1.37", command: sleep 300, healthcheck: {test: "false", interval: 1s, retries: 1}}`,
		"exited":    `{image: "busybox:1.37", command: "false", healthcheck: {test: "true", interval: 1s}}`,
		"unchecked": `{image: "busybox:1.37", command: sleep 300}`,
	} {
		p := e.project(t, "services:\n  "+name+": "+service+
			"\n  after: {image: \"busybox:1.37\", depends_on: {"+name+": {condition: service_healthy}}}\n", nil)
		_, err := e.engine.Up(e.ctx, p, compose.UpOptions{WaitTimeout: time.Minute})
		if err == nil || !strings.Contains(err.Error(), "depends on "+name) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}
