//go:build integration

package compose_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/compose"
)

func TestImageOperations(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, `
services:
  web:
    build:
      context: .
      dockerfile: Other
      additional_contexts: {extra: ./more, base: "docker-image://busybox:1.37"}
      no_cache: true
    command: sleep 300
  gone: {image: "localhost:1/nothing", pull_policy: never}
  far: {image: "localhost:1/nothing", pull_policy: always, profiles: [far]}
`, nil)
	for name, content := range map[string]string{
		"Other":     "FROM base\nCOPY --from=extra file /extra\n",
		"more/file": "more\n",
	} {
		path := filepath.Join(e.dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	image := "image " + e.name + "-web built"

	var output strings.Builder
	report, err := e.engine.Build(e.ctx, p, compose.BuildOptions{Services: []string{"web"}, Output: &output})
	if err != nil || !slices.Equal(changes(report), []string{image}) || output.Len() == 0 {
		t.Fatalf("build = %v, %v", changes(report), err)
	}

	// Nothing to pull: one image is built, the other never pulled.
	report, err = e.engine.Pull(e.ctx, p, compose.PullOptions{Services: []string{"web", "gone"}})
	if err != nil || len(report.Changes) != 0 {
		t.Errorf("pull = %v, %v", changes(report), err)
	}
	if _, err := e.engine.Up(e.ctx, p, compose.UpOptions{Services: []string{"gone"}}); err == nil ||
		!strings.Contains(err.Error(), "pull_policy is never") {
		t.Errorf("never = %v", err)
	}
	if _, err := e.engine.Up(e.ctx, p, compose.UpOptions{Services: []string{"web"}, Pull: "sometimes"}); err == nil {
		t.Error("unknown pull policy accepted")
	}

	// Built images are pushed only if they have a name.
	report, err = e.engine.Push(e.ctx, p, compose.PushOptions{})
	if err != nil || len(report.Changes) != 0 {
		t.Errorf("push = %v, %v", changes(report), err)
	}
	for _, unknown := range [](func() error){
		func() error {
			_, err := e.engine.Build(e.ctx, p, compose.BuildOptions{Services: []string{"x"}})
			return err
		},
		func() error {
			_, err := e.engine.Containers(e.ctx, e.name, compose.ListOptions{Services: []string{"x"}})
			return err
		},
		func() error { _, err := e.engine.Exec(e.ctx, e.name, "x", compose.ExecOptions{}); return err },
		func() error { _, _, err := e.engine.Run(e.ctx, p, "x", compose.RunOptions{}); return err },
		func() error { _, err := e.engine.Scale(e.ctx, p, "x", 1, compose.UpOptions{}); return err },
		func() error { _, err := e.engine.Down(e.ctx, "", compose.DownOptions{}); return err },
	} {
		if unknown() == nil {
			t.Error("unknown service accepted")
		}
	}

	e.up(t, p, compose.UpOptions{Services: []string{"web"}, Build: true})
	if got := e.read(t, "web-1", "/extra"); got != "more\n" {
		t.Errorf("extra = %q", got)
	}
}
