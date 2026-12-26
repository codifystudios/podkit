//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"io"
	"slices"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/errdefs"
)

// importImage creates a small image that needs no base image.
func importImage(ctx context.Context, t *testing.T, cli *client.Client) (string, string) {
	t.Helper()

	name := "localhost/" + randName(t) + ":v1"
	id, err := cli.Images().Import(ctx, tarOf(t, map[string]string{"hello": name}), image.ImportOptions{
		Reference: name, Changes: []string{"CMD /hello"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		force, ignore := true, true
		if _, err := cli.Images().Remove(context.Background(), id, image.RemoveOptions{Force: &force, Ignore: &ignore}); err != nil {
			t.Errorf("remove image: %v", err)
		}
	})
	return id, name
}

func hasImage(ctx context.Context, t *testing.T, cli *client.Client, reference string) bool {
	t.Helper()

	exists, err := cli.Images().Exists(ctx, reference)
	if err != nil {
		t.Fatal(err)
	}
	return exists
}

func TestImageRemove(t *testing.T) {
	ctx, cli := newClient(t)
	checkImages(ctx, t, cli)
	none := image.RemoveOptions{}

	for _, byID := range []bool{false, true} {
		id, name := importImage(ctx, t, cli)
		target := name
		if byID {
			target = id
		}
		report, err := cli.Images().Remove(ctx, target, none)
		if err != nil || len(report.Deleted) != 1 || !slices.Contains(report.Untagged, name) {
			t.Errorf("Remove(byID=%v) = %+v, %v", byID, report, err)
		}
		if hasImage(ctx, t, cli, id) {
			t.Error("image still exists")
		}
	}

	id, name := importImage(ctx, t, cli)
	repository := "localhost/" + randName(t)
	if err := cli.Images().Tag(ctx, id, image.TagOptions{Repository: repository, Tag: "alias"}); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Images().Remove(ctx, id, none); err == nil {
		t.Error("removing an image with two names by ID succeeded")
	}
	report, err := cli.Images().Remove(ctx, repository+":alias", none)
	if err != nil || len(report.Deleted) != 0 || !slices.Contains(report.Untagged, repository+":alias") {
		t.Errorf("untag = %+v, %v", report, err)
	}
	if !hasImage(ctx, t, cli, name) {
		t.Error("other name is gone")
	}
}

func TestImageRemoveMissing(t *testing.T) {
	ctx, cli := newClient(t)
	name := "localhost/" + randName(t) + ":missing"

	if _, err := cli.Images().Remove(ctx, name, image.RemoveOptions{}); !errdefs.IsNotFound(err) {
		t.Errorf("Remove() = %v", err)
	}
	ignore := true
	if _, err := cli.Images().Remove(ctx, name, image.RemoveOptions{Ignore: &ignore}); err != nil {
		t.Errorf("Remove(ignore) = %v", err)
	}
}

func TestImageRemoveInUse(t *testing.T) {
	ctx, cli := newClient(t)
	checkImages(ctx, t, cli)
	id, name := importImage(ctx, t, cli)

	created, err := cli.Containers().Create(ctx, container.CreateSpec{Image: name})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rmCtr(t, cli, created.ID) })

	if _, err := cli.Images().Remove(ctx, name, image.RemoveOptions{}); !errdefs.IsConflict(err) {
		t.Errorf("Remove() = %v", err)
	}
	force := true
	if _, err := cli.Images().Remove(ctx, name, image.RemoveOptions{Force: &force}); err != nil {
		t.Fatal(err)
	}
	if exists, err := cli.Containers().Exists(ctx, created.ID); err != nil || exists {
		t.Errorf("container exists = %v, %v", exists, err)
	}
	if hasImage(ctx, t, cli, id) {
		t.Error("image still exists")
	}
}

func TestImageSaveLoad(t *testing.T) {
	ctx, cli := newClient(t)
	checkImages(ctx, t, cli)

	firstID, first := importImage(ctx, t, cli)
	secondID, second := importImage(ctx, t, cli)

	for _, tt := range []struct {
		names []string
		save  func() (io.ReadCloser, error)
	}{
		{[]string{first}, func() (io.ReadCloser, error) {
			return cli.Images().Save(ctx, first, image.SaveOptions{Format: image.SaveFormatOCIArchive})
		}},
		{[]string{first, second}, func() (io.ReadCloser, error) {
			return cli.Images().SaveMany(ctx, []string{first, second}, image.SaveManyOptions{
				SaveOptions: image.SaveOptions{Format: image.SaveFormatDockerArchive},
			})
		}},
	} {
		saved, err := tt.save()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(saved)
		saved.Close()
		if err != nil {
			t.Fatal(err)
		}
		removed, err := cli.Images().RemoveMany(ctx, tt.names, image.RemoveManyOptions{})
		if err != nil {
			t.Fatalf("RemoveMany() = %+v, %v", removed, err)
		}
		loaded, err := cli.Images().Load(ctx, bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range tt.names {
			info, err := cli.Images().Inspect(ctx, name)
			want := map[string]string{first: firstID, second: secondID}[name]
			if err != nil || info.ID != want {
				t.Errorf("%s: ID = %q, want %q, %v (loaded %v)", name, info.ID, want, err, loaded.Names)
			}
		}
	}
}
