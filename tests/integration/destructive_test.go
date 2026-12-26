//go:build integration

package integration_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/artifact"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/api/types/pod"
	"github.com/codifystudios/podkit/api/types/quadlet"
	"github.com/codifystudios/podkit/client"
)

// isolated returns a client for tests that remove everything of a kind. They
// only run in the throwaway containers of tests/matrix.
func isolated(t *testing.T) (context.Context, *client.Client) {
	t.Helper()

	if os.Getenv("PODKIT_IT_ISOLATED") != "1" {
		t.Skip("removes all objects of a kind; runs in tests/matrix only")
	}
	return newClient(t)
}

func TestImagePrune(t *testing.T) {
	ctx, cli := isolated(t)
	all := true

	keep, _ := importImage(ctx, t, cli)
	drop, name := importImage(ctx, t, cli)
	label := "io.podkit.test=" + randName(t)
	labeled := "localhost/" + randName(t) + ":v1"
	labeledID, err := cli.Images().Import(ctx, tarOf(t, map[string]string{"a": labeled}), image.ImportOptions{
		Reference: labeled, Changes: []string{"LABEL " + label},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := cli.Images().Prune(ctx, image.PruneOptions{Confirm: true}); err != nil {
		t.Fatal(err)
	}
	if !hasImage(ctx, t, cli, name) {
		t.Fatal("pruning dangling images removed a tagged one")
	}

	options := image.PruneOptions{Confirm: true, All: &all, Filters: filters.Args{"label": {label}}}
	if _, err := cli.Images().Prune(ctx, options); err != nil {
		t.Fatal(err)
	}
	if hasImage(ctx, t, cli, labeledID) || !hasImage(ctx, t, cli, keep) || !hasImage(ctx, t, cli, drop) {
		t.Error("the label filter did not select the image")
	}

	if _, err := cli.Images().Prune(ctx, image.PruneOptions{Confirm: true, All: &all}); err != nil {
		t.Fatal(err)
	}
	if hasImage(ctx, t, cli, keep) || hasImage(ctx, t, cli, drop) {
		t.Error("unused images are left")
	}
}

func TestRemoveAllArtifactsAndQuadlets(t *testing.T) {
	ctx, cli := isolated(t)

	name := "localhost/" + randName(t) + ":v1"
	if _, err := cli.Artifacts().Add(ctx, name, "f", strings.NewReader("x"), artifact.AddOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Artifacts().RemoveMany(ctx, nil, artifact.RemoveOptions{All: true, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	if list, err := cli.Artifacts().List(ctx); err != nil || len(list) != 0 {
		t.Errorf("artifacts = %v, %v", list, err)
	}

	// Installing and removing reload systemd by default.
	unit := randName(t) + ".container"
	files := []quadlet.File{{Name: unit, Content: strings.NewReader("[Container]\nImage=" + busybox + "\n")}}
	if _, err := cli.Quadlets().Install(ctx, files, quadlet.InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Quadlets().RemoveMany(ctx, nil, quadlet.RemoveOptions{All: true, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	if list, err := cli.Quadlets().List(ctx, quadlet.ListOptions{}); err != nil || len(list) != 0 {
		t.Errorf("quadlets = %v, %v", list, err)
	}
}

func TestImageAndPodRemoveAll(t *testing.T) {
	ctx, cli := isolated(t)

	if _, err := cli.Pods().Create(ctx, pod.CreateSpec{Name: randName(t)}); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Pods().Prune(ctx, pod.PruneOptions{Confirm: true}); err != nil {
		t.Fatal(err)
	}

	id, _ := importImage(ctx, t, cli)
	options := image.RemoveManyOptions{All: true, Confirm: true, Force: true}
	if _, err := cli.Images().RemoveMany(ctx, nil, options); err != nil {
		t.Fatal(err)
	}
	if hasImage(ctx, t, cli, id) {
		t.Error("image still exists")
	}
}
