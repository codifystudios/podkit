package containers_test

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/image"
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

const base = "/v6.2.1/libpod/containers/web/"

func TestRemainingActions(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		request string
		call    func(*client.Client) error
	}{
		{"POST " + base + "init", func(c *client.Client) error { return c.Containers().Init(ctx, "web") }},
		{"POST " + base + "unmount", func(c *client.Client) error { return c.Containers().Unmount(ctx, "web") }},
		{"POST " + base + "resize?h=24&w=80", func(c *client.Client) error {
			return c.Containers().Resize(ctx, "web", container.ResizeOptions{Height: 24, Width: 80})
		}},
		{"GET " + base + "changes?diffType=container&parent=abc", func(c *client.Client) error {
			_, _ = c.Containers().Diff(ctx, "web", container.DiffOptions{Parent: "abc", Type: image.ChangesContainer})
			return nil
		}},
		{"GET " + base + "json?size=true", func(c *client.Client) error {
			_, err := c.Containers().Inspect(ctx, "web", container.InspectOptions{Size: true})
			return err
		}},
		{"GET " + base + "exists?external=true", func(c *client.Client) error {
			_, err := c.Containers().Exists(ctx, "web", container.ExistsOptions{External: true})
			return err
		}},
		{"POST " + base + "checkpoint?createImage=snap&keep=true&printStats=true", func(c *client.Client) error {
			_, err := c.Containers().Checkpoint(ctx, "web", container.CheckpointOptions{Keep: true, PrintStats: true, CreateImage: "snap"})
			return err
		}},
		{"POST " + base + "restore?name=copy&pod=p&publishPorts=80%3A80+443%3A443", func(c *client.Client) error {
			_, err := c.Containers().Restore(ctx, "web", container.RestoreOptions{Name: "copy", Pod: "p", PublishPorts: []string{"80:80", "443:443"}})
			return err
		}},
		{"POST /v6.2.1/libpod/containers/import/restore?import=true", func(c *client.Client) error {
			_, err := c.Containers().RestoreImport(ctx, strings.NewReader(""), container.RestoreOptions{})
			return err
		}},
	} {
		if err := tc.call(newClient(t, tc.request, "", 200, `{"Id":"abc"}`)); err != nil {
			t.Errorf("%s: %v", tc.request, err)
		}
	}
}

func TestCommitMountAndExport(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST /v6.2.1/libpod/commit?changes=CMD+sh&container=web&pause=false&repo=img&tag=v1", "", 200, `{"Id":"abc"}`)
	pause := false
	id, err := cli.Containers().Commit(ctx, "web", container.CommitOptions{
		Repository: "img", Tag: "v1", Changes: []string{"CMD sh"}, Pause: &pause,
	})
	if err != nil || id != "abc" {
		t.Errorf("commit = %q, error = %v", id, err)
	}

	cli = newClient(t, "POST "+base+"mount", "", 200, "/mnt/web\n")
	if path, err := cli.Containers().Mount(ctx, "web"); err != nil || path != "/mnt/web" {
		t.Errorf("mount = %q, error = %v", path, err)
	}

	cli = newClient(t, "GET /v6.2.1/libpod/containers/showmounted", "", 200, `{"abc":"/mnt/web"}`)
	if paths, err := cli.Containers().Mounted(ctx); err != nil || paths["abc"] != "/mnt/web" {
		t.Errorf("mounted = %v, error = %v", paths, err)
	}

	cli = newClient(t, "POST "+base+"checkpoint?export=true", "", 200, "tar")
	body, err := cli.Containers().CheckpointExport(ctx, "web", container.CheckpointOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	if data, _ := io.ReadAll(body); string(data) != "tar" {
		t.Errorf("export = %q", data)
	}
}

func TestPruneStopped(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "", "", 200, "")
	if _, err := cli.Containers().Prune(ctx, container.PruneOptions{}); err == nil {
		t.Error("prune without confirmation succeeded")
	}

	cli = newClient(t, "POST /v6.2.1/libpod/containers/prune?filters=%7B%22label%22%3A%5B%22a%3D1%22%5D%7D", "", 200,
		`[{"Id":"a","Size":5},{"Id":"b","Err":"busy"}]`)
	f := filters.New()
	f.Add("label", "a=1")
	reports, err := cli.Containers().Prune(ctx, container.PruneOptions{Confirm: true, Filters: f})
	if len(reports) != 2 || reports[0].Size != 5 || err == nil || !strings.Contains(err.Error(), "busy") {
		t.Errorf("reports = %+v, error = %v", reports, err)
	}
}

func TestUsage(t *testing.T) {
	cli := newClient(t, "GET "+base+"stats?stream=false", "", 200,
		`{"Id":"abc","read":"2026-01-02T03:04:05Z","cpu_stats":{"cpu":1.5},"memory_stats":{"usage":7},"blkio_stats":{"io_service_bytes_recursive":[{"op":"read","value":9}]}}`)
	stream, err := cli.Containers().Usage(context.Background(), "web", container.UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	u, err := stream.Next()
	if err != nil || u.ID != "abc" || u.CPUStats.Percent != 1.5 || u.MemoryStats.Usage != 7 || u.BlkioStats.Bytes[0].Value != 9 {
		t.Errorf("usage = %+v, error = %v", u, err)
	}
	if _, err := stream.Next(); err != io.EOF {
		t.Errorf("end = %v", err)
	}
}

func TestAttachQuery(t *testing.T) {
	cli := newClient(t, "POST "+base+"attach?logs=false&stderr=true&stdin=false&stdout=true&stream=true", "", 404, `{"message":"gone"}`)
	if _, err := cli.Containers().Attach(context.Background(), "web", container.AttachOptions{}); !errdefs.IsNotFound(err) {
		t.Errorf("error = %v", err)
	}
}

func TestArchive(t *testing.T) {
	ctx := context.Background()
	stat := base64.StdEncoding.EncodeToString([]byte(`{"name":"etc","size":3,"mtime":"2026-01-02T03:04:05Z"}`))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.Method + " " + r.URL.RequestURI() {
		case "HEAD " + base + "archive?path=%2Fetc":
			w.Header().Set("X-Docker-Container-Path-Stat", stat)
		case "GET " + base + "archive?path=%2Fetc":
			io.WriteString(w, "tar")
		case "PUT " + base + "archive?copyUIDGID=false&noOverwriteDirNonDir=true&path=%2Fetc&rename=%7B%22a%22%3A%22b%22%7D":
			if string(body) != "tar" || r.Header.Get("Content-Type") != "application/x-tar" {
				t.Errorf("upload = %q, headers = %v", body, r.Header)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	cli, err := client.New(client.WithHost(server.URL), client.WithVersion("6.2.1"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	c := cli.Containers()

	if s, err := c.StatPath(ctx, "web", "/etc"); err != nil || s.Name != "etc" || s.Size != 3 {
		t.Errorf("stat = %+v, error = %v", s, err)
	}
	if _, err := c.StatPath(ctx, "web", "/missing"); !errdefs.IsNotFound(err) {
		t.Errorf("missing = %v", err)
	}

	body, err := c.CopyFrom(ctx, "web", "/etc")
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	if data, _ := io.ReadAll(body); string(data) != "tar" {
		t.Errorf("download = %q", data)
	}

	chown := false
	err = c.CopyTo(ctx, "web", "/etc", strings.NewReader("tar"), container.CopyOptions{Chown: &chown, NoOverwriteDirNonDir: true, Rename: map[string]string{"a": "b"}})
	if err != nil {
		t.Error(err)
	}
}

func TestCommitProgressAndConfig(t *testing.T) {
	ctx := context.Background()
	const request = "POST /v6.2.1/libpod/commit?container=web&stream=true"

	cli := newClient(t, request, `{"Cmd":["sh"]}`, 200, `{"stream":"copying\n"}{"stream":"abc"}`)
	var progress strings.Builder
	id, err := cli.Containers().Commit(ctx, "web", container.CommitOptions{
		Config: &container.ImageConfig{Cmd: []string{"sh"}}, Progress: &progress,
	})
	if err != nil || id != "abc" || progress.String() != "copying\n" {
		t.Errorf("id = %q, progress = %q, error = %v", id, progress.String(), err)
	}

	cli = newClient(t, request, "", 200, `{"errorDetail":{"message":"disk full"}}`)
	_, err = cli.Containers().Commit(ctx, "web", container.CommitOptions{Progress: io.Discard})
	if err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Errorf("error = %v", err)
	}
}

func TestUsageOneShot(t *testing.T) {
	cli := newClient(t, "GET "+base+"stats?one-shot=true&stream=false", "", 200, "")
	stream, err := cli.Containers().Usage(context.Background(), "web", container.UsageOptions{OneShot: true})
	if err != nil {
		t.Fatal(err)
	}
	stream.Close()
}
