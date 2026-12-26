package volumes_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/volume"
	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/errdefs"
)

func newClient(t *testing.T, wantRequest, wantBody string, status int, response string) *client.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Method + " " + r.URL.RequestURI(); got != wantRequest {
			t.Errorf("request = %q, want %q", got, wantRequest)
		}
		body, _ := io.ReadAll(r.Body)
		if got := strings.TrimSpace(string(body)); got != wantBody {
			t.Errorf("body = %s, want %s", got, wantBody)
		}
		w.WriteHeader(status)
		io.WriteString(w, response)
	}))
	t.Cleanup(server.Close)

	cli, err := client.New(client.WithHost(server.URL), client.WithVersion("6.2.1"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	return cli
}

func TestCreate(t *testing.T) {
	cli := newClient(t, "POST /v6.2.1/libpod/volumes/create",
		`{"Name":"data","Options":{"o":"noexec"},"IgnoreIfExists":true}`, 201, `{"Name":"data","Mountpoint":"/x"}`)

	result, err := cli.Volumes().Create(context.Background(), volume.CreateOptions{
		Name: "data", Options: map[string]string{"o": "noexec"}, IgnoreIfExists: true,
	})
	if err != nil || result.Mountpoint != "/x" {
		t.Errorf("result = %+v, error = %v", result, err)
	}
}

func TestQueries(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "GET /v6.2.1/libpod/volumes/json", "", 200, `[{"Name":"data"}]`)
	if list, err := cli.Volumes().List(ctx, volume.ListOptions{}); err != nil || len(list) != 1 {
		t.Errorf("list = %+v, error = %v", list, err)
	}

	cli = newClient(t, "GET /v6.2.1/libpod/volumes/data/json", "", 404, `{"message":"no such volume"}`)
	if _, err := cli.Volumes().Inspect(ctx, "data"); !errdefs.IsNotFound(err) {
		t.Errorf("error = %v, want not found", err)
	}

	for status, want := range map[int]bool{204: true, 404: false} {
		cli := newClient(t, "GET /v6.2.1/libpod/volumes/data/exists", "", status, "")
		if got, err := cli.Volumes().Exists(ctx, "data"); err != nil || got != want {
			t.Errorf("Exists with status %d = %t, %v", status, got, err)
		}
	}
}

func TestRenameAndRemove(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST /v6.2.1/libpod/volumes/data/rename?newName=new", "", 204, "")
	if err := cli.Volumes().Rename(ctx, "data", "new"); err != nil {
		t.Fatal(err)
	}

	cli = newClient(t, "DELETE /v6.2.1/libpod/volumes/data?force=true", "", 409, `{"message":"volume is being used"}`)
	if err := cli.Volumes().Remove(ctx, "data", volume.RemoveOptions{Force: true}); !errdefs.IsConflict(err) {
		t.Errorf("error = %v, want conflict", err)
	}
}

func TestPrune(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST /v6.2.1/libpod/volumes/prune?dryrun=true", "", 200,
		`[{"Id":"one","Size":3,"Err":null},{"Id":"two","Err":"in use"}]`)
	reports, err := cli.Volumes().Prune(ctx, volume.PruneOptions{DryRun: true})
	if err == nil || len(reports) != 2 || reports[0].Size != 3 || reports[1].Error != "in use" {
		t.Errorf("reports = %+v, error = %v", reports, err)
	}

	if _, err := cli.Volumes().Prune(ctx, volume.PruneOptions{}); err == nil {
		t.Error("prune without confirmation must fail")
	}
}

func TestExportImport(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "GET /v6.2.1/libpod/volumes/data/export", "", 200, "archive")
	stream, err := cli.Volumes().Export(ctx, "data")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if content, _ := io.ReadAll(stream); string(content) != "archive" {
		t.Errorf("content = %q", content)
	}

	cli = newClient(t, "POST /v6.2.1/libpod/volumes/data/import", "archive", 204, "")
	if err := cli.Volumes().Import(ctx, "data", strings.NewReader("archive")); err != nil {
		t.Fatal(err)
	}
	if err := cli.Volumes().Import(ctx, "data", nil); err == nil {
		t.Error("nil archive must fail")
	}
}
