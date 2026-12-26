//go:build integration

package integration_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/quadlet"
)

// The unit is never started and systemd is not reloaded.
func TestQuadlets(t *testing.T) {
	ctx, cli := newClient(t)
	name := randName(t) + ".container"
	content := "[Container]\nImage=" + busybox + "\nExec=true\n"
	reload := false

	installed, err := cli.Quadlets().Install(ctx,
		[]quadlet.File{{Name: name, Content: strings.NewReader(content)}},
		quadlet.InstallOptions{ReloadSystemd: &reload})
	if err != nil || installed.Installed[name] == "" {
		t.Fatalf("installed = %+v, error = %v", installed, err)
	}
	t.Cleanup(func() {
		opts := quadlet.RemoveOptions{Ignore: true, ReloadSystemd: &reload}
		if _, err := cli.Quadlets().Remove(context.Background(), name, opts); err != nil {
			t.Errorf("remove quadlet: %v", err)
		}
	})

	list, err := cli.Quadlets().List(ctx, quadlet.ListOptions{})
	if err != nil || !slices.ContainsFunc(list, func(s quadlet.Summary) bool { return s.Name == name }) {
		t.Errorf("list = %+v, error = %v", list, err)
	}
	if text, err := cli.Quadlets().File(ctx, name); err != nil || text != content {
		t.Errorf("file = %q, error = %v", text, err)
	}
	if ok, err := cli.Quadlets().Exists(ctx, name); err != nil || !ok {
		t.Errorf("exists = %v, error = %v", ok, err)
	}

	removed, err := cli.Quadlets().RemoveMany(ctx, []string{name}, quadlet.RemoveOptions{ReloadSystemd: &reload})
	if err != nil || !slices.Contains(removed, name) {
		t.Errorf("removed = %v, error = %v", removed, err)
	}
	if ok, err := cli.Quadlets().Exists(ctx, name); err != nil || ok {
		t.Errorf("exists = %v, error = %v", ok, err)
	}
	_, err = cli.Quadlets().Remove(ctx, name, quadlet.RemoveOptions{ReloadSystemd: &reload})
	t.Logf("removing a missing quadlet: %v", err)
	if err == nil {
		t.Error("removing a missing quadlet succeeded")
	}
}
