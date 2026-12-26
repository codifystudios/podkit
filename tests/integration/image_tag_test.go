//go:build integration

package integration_test

import (
	"context"
	"slices"
	"testing"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/errdefs"
)

func assertTags(ctx context.Context, t *testing.T, cli *client.Client, id string, want ...string) {
	t.Helper()

	inspect, err := cli.Images().Inspect(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	got := slices.Clone(inspect.RepoTags)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("tags = %v, want %v", got, want)
	}
}

func TestImageTagUntag(t *testing.T) {
	ctx, cli := newClient(t)
	checkImages(ctx, t, cli)

	repository := "localhost/" + randName(t)
	source, stable, latest := repository+":source", repository+":stable", repository+":latest"
	id := buildImage(ctx, t, cli, source)

	tag := func(name, tag string) {
		t.Helper()
		if err := cli.Images().Tag(ctx, name, image.TagOptions{Repository: repository, Tag: tag}); err != nil {
			t.Fatal(err)
		}
	}
	untag := func(name string, opts image.UntagOptions) {
		t.Helper()
		if err := cli.Images().Untag(ctx, name, opts); err != nil {
			t.Fatal(err)
		}
	}

	tag(source, "stable") // by name
	tag(id, "")           // by ID, default tag
	assertTags(ctx, t, cli, id, source, stable, latest)

	missing := repository + ":missing"
	if err := cli.Images().Tag(ctx, missing, image.TagOptions{Repository: repository}); !errdefs.IsNotFound(err) {
		t.Fatalf("tag missing image: %v", err)
	}
	if err := cli.Images().Untag(ctx, missing, image.UntagOptions{Repository: repository}); !errdefs.IsNotFound(err) {
		t.Fatalf("untag missing image: %v", err)
	}
	assertTags(ctx, t, cli, id, source, stable, latest)

	untag(source, image.UntagOptions{Repository: repository, Tag: "stable"})
	assertTags(ctx, t, cli, id, source, latest)

	untag(id, image.UntagOptions{Repository: repository})
	assertTags(ctx, t, cli, id, source)

	tag(id, "stable")
	tag(id, "")
	untag(id, image.UntagOptions{All: true})
	assertTags(ctx, t, cli, id)
}
