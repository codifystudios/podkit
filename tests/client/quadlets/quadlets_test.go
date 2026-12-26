package quadlets_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/quadlet"
	"github.com/codifystudios/podkit/client"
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

func serve(t *testing.T, handler http.HandlerFunc) *client.Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	cli, err := client.New(client.WithHost(server.URL), client.WithVersion("6.2.1"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	return cli
}

const base = "/v6.2.1/libpod/quadlets"

func TestQueries(t *testing.T) {
	ctx := context.Background()

	f := filters.New()
	f.Add("name", "web")
	cli := newClient(t, "GET "+base+"/json?filters=%7B%22name%22%3A%5B%22web%22%5D%7D", "", 200, `[{"Name":"web.container","UnitName":"web.service"}]`)
	list, err := cli.Quadlets().List(ctx, quadlet.ListOptions{Filters: f})
	if err != nil || len(list) != 1 || list[0].UnitName != "web.service" {
		t.Errorf("list = %+v, error = %v", list, err)
	}

	cli = newClient(t, "GET "+base+"/web.container/file", "", 200, "[Container]\n")
	if text, err := cli.Quadlets().File(ctx, "web.container"); err != nil || text != "[Container]\n" {
		t.Errorf("file = %q, error = %v", text, err)
	}

	for status, want := range map[int]bool{204: true, 404: false} {
		cli = newClient(t, "GET "+base+"/web/exists", "", status, "")
		if ok, err := cli.Quadlets().Exists(ctx, "web"); err != nil || ok != want {
			t.Errorf("exists(%d) = %v, %v", status, ok, err)
		}
	}
}

func TestInstall(t *testing.T) {
	cli := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Method + " " + r.URL.RequestURI(); got != "POST "+base+"?reload-systemd=false&replace=true" {
			t.Errorf("request = %s", got)
		}
		reader, err := r.MultipartReader()
		if err != nil {
			t.Error(err)
			return
		}
		part, err := reader.NextPart()
		if err != nil || part.FileName() != "web.container" {
			t.Errorf("part = %v, error = %v", part, err)
		}
		io.WriteString(w, `{"InstalledQuadlets":{"/tmp/x/quadlets/web.container":"/home/u/web.container"},"QuadletErrors":{}}`)
	})
	reload := false
	report, err := cli.Quadlets().Install(context.Background(),
		[]quadlet.File{{Name: "web.container", Content: strings.NewReader("[Container]")}},
		quadlet.InstallOptions{Replace: true, ReloadSystemd: &reload})
	if err != nil || report.Installed["web.container"] != "/home/u/web.container" {
		t.Errorf("report = %+v, error = %v", report, err)
	}
	if _, err := cli.Quadlets().Install(context.Background(), nil, quadlet.InstallOptions{}); err == nil {
		t.Error("no files accepted")
	}
}

func TestRemove(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "DELETE "+base+"/web.container?force=true", "", 200, `{"Removed":["web.container"],"Errors":{}}`)
	removed, err := cli.Quadlets().Remove(ctx, "web.container", quadlet.RemoveOptions{Force: true})
	if err != nil || len(removed) != 1 {
		t.Errorf("removed = %v, error = %v", removed, err)
	}

	cli = newClient(t, "DELETE "+base+"?quadlets=a&quadlets=b", "", 200, `{"Removed":["a"],"Errors":{"b":{}}}`)
	removed, err = cli.Quadlets().RemoveMany(ctx, []string{"a", "b"}, quadlet.RemoveOptions{})
	if len(removed) != 1 || err == nil || !strings.Contains(err.Error(), `"b"`) {
		t.Errorf("removed = %v, error = %v", removed, err)
	}

	cli = newClient(t, "", "", 200, "")
	for _, opts := range []quadlet.RemoveOptions{{All: true}, {}} {
		if _, err := cli.Quadlets().RemoveMany(ctx, nil, opts); err == nil {
			t.Errorf("%+v accepted", opts)
		}
	}

	cli = newClient(t, "DELETE "+base+"?all=true", "", 200, `{"Removed":[]}`)
	if _, err := cli.Quadlets().RemoveMany(ctx, nil, quadlet.RemoveOptions{All: true, Confirm: true}); err != nil {
		t.Error(err)
	}
}
