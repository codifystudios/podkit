package manifests_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/manifest"
	"github.com/codifystudios/podkit/api/types/registry"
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

const base = "/v6.2.1/libpod/manifests/"

func TestCreateQueriesRemove(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST "+base+"localhost%2Flist?all=true&amend=true&annotations=%7B%22a%22%3A%221%22%2C%22b%22%3A%222%22%7D&images=x&images=y", "", 200, `{"Id":"abc"}`)
	id, err := cli.Manifests().Create(ctx, "localhost/list", manifest.CreateOptions{
		Images: []string{"x", "y"}, All: true, Amend: true, Annotations: map[string]string{"b": "2", "a": "1"},
	})
	if err != nil || id != "abc" {
		t.Errorf("id = %q, error = %v", id, err)
	}

	cli = newClient(t, "GET "+base+"list/json?tlsVerify=false", "", 200,
		`{"schemaVersion":2,"manifests":[{"digest":"sha256:a","platform":{"architecture":"arm64","os.version":"1"}}]}`)
	verify := false
	list, err := cli.Manifests().Inspect(ctx, "list", manifest.RegistryOptions{TLSVerify: &verify})
	if err != nil || list.Manifests[0].Platform.Architecture != "arm64" || list.Manifests[0].Platform.OSVersion != "1" {
		t.Errorf("list = %+v, error = %v", list, err)
	}

	for status, want := range map[int]bool{204: true, 404: false} {
		cli = newClient(t, "GET "+base+"list/exists", "", status, "")
		if ok, err := cli.Manifests().Exists(ctx, "list"); err != nil || ok != want {
			t.Errorf("exists(%d) = %v, %v", status, ok, err)
		}
	}

	cli = newClient(t, "DELETE "+base+"list?ignore=true", "", 200, `{"Deleted":["abc"],"Errors":[]}`)
	if r, err := cli.Manifests().Remove(ctx, "list", manifest.RemoveOptions{Ignore: true}); err != nil || len(r.Deleted) != 1 {
		t.Errorf("remove = %+v, error = %v", r, err)
	}
}

func TestModify(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "PUT "+base+"list", `{"operation":"update","images":["x"],"all":true,"arch":"arm64","os_version":"1","index_annotations":{"a":"1"}}`, 200, `{"Id":"abc","images":["x"]}`)
	r, err := cli.Manifests().Add(ctx, "list", []string{"x"}, manifest.AddOptions{
		All:       true,
		Overrides: manifest.Overrides{Arch: "arm64", OSVersion: "1", IndexAnnotations: map[string]string{"a": "1"}},
	})
	if err != nil || r.ID != "abc" || len(r.Images) != 1 {
		t.Errorf("add = %+v, error = %v", r, err)
	}

	cli = newClient(t, "PUT "+base+"list", `{"operation":"annotate","subject":"s"}`, 200, `{"Id":"abc"}`)
	if _, err := cli.Manifests().Annotate(ctx, "list", nil, manifest.Overrides{Subject: "s"}); err != nil {
		t.Error(err)
	}

	cli = newClient(t, "PUT "+base+"list", `{"operation":"remove","images":["sha256:a","sha256:b"]}`, 409,
		`{"Id":"abc","images":["sha256:a"],"errors":[{}]}`)
	r, err = cli.Manifests().RemoveImages(ctx, "list", []string{"sha256:a", "sha256:b"})
	if !errdefs.IsConflict(err) || r.ID != "abc" || len(r.Images) != 1 || !strings.Contains(err.Error(), "1 item(s) failed") {
		t.Errorf("partial = %+v, error = %v", r, err)
	}

	cli = newClient(t, "PUT "+base+"list", `{"operation":"remove","images":["sha256:a"]}`, 400, `{"Id":"abc","errors":["unknown digest"]}`)
	_, err = cli.Manifests().RemoveImages(ctx, "list", []string{"sha256:a"})
	if !errdefs.IsInvalidParameter(err) || !strings.Contains(err.Error(), "unknown digest") {
		t.Errorf("error = %v", err)
	}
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

func TestAuthAndArtifact(t *testing.T) {
	ctx := context.Background()

	cli := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Registry-Auth") == "" {
			t.Error("credentials missing")
		}
		io.WriteString(w, `{"Id":"abc"}`)
	})
	auth := &registry.AuthConfig{Username: "u", Password: "p"}
	if _, err := cli.Manifests().Add(ctx, "list", []string{"x"}, manifest.AddOptions{RegistryOptions: manifest.RegistryOptions{Auth: auth}}); err != nil {
		t.Error(err)
	}

	cli = serve(t, func(w http.ResponseWriter, r *http.Request) {
		reader, err := r.MultipartReader()
		if err != nil {
			t.Error(err)
			return
		}
		var parts []string
		for {
			part, err := reader.NextPart()
			if err != nil {
				break
			}
			data, _ := io.ReadAll(part)
			parts = append(parts, part.FileName()+"="+string(data))
		}
		want := `={"operation":"update","artifact_type":"t"}|a.txt=one|b.txt=two`
		if got := strings.Join(parts, "|"); got != want {
			t.Errorf("parts = %s", got)
		}
		io.WriteString(w, `{"Id":"abc","files":["a.txt","b.txt"]}`)
	})
	kind := "t"
	files := []manifest.File{{Name: "dir/a.txt", Content: strings.NewReader("one")}, {Name: "b.txt", Content: strings.NewReader("two")}}
	r, err := cli.Manifests().AddArtifact(ctx, "list", files, manifest.ArtifactOptions{Type: &kind})
	if err != nil || len(r.Files) != 2 {
		t.Errorf("artifact = %+v, error = %v", r, err)
	}

	twice := []manifest.File{{Name: "a/x", Content: strings.NewReader("")}, {Name: "b/x", Content: strings.NewReader("")}}
	for _, files := range [][]manifest.File{nil, twice} {
		if _, err := cli.Manifests().AddArtifact(ctx, "list", files, manifest.ArtifactOptions{}); err == nil {
			t.Errorf("%d files accepted", len(files))
		}
	}
}

func TestPush(t *testing.T) {
	ctx := context.Background()
	const path = "POST " + base + "list/registry/host%2Frepo:v1"

	cli := newClient(t, path+"?all=true&quiet=true", "", 200, `{"Id":"sha256:a"}`)
	digest, err := cli.Manifests().Push(ctx, "list", "host/repo:v1", manifest.PushOptions{All: true})
	if err != nil || digest != "sha256:a" {
		t.Errorf("digest = %q, error = %v", digest, err)
	}

	for response, want := range map[string]string{
		"{\"stream\":\"copy\\n\"}\n{\"Id\":\"sha256:a\"}\n":  "",
		"{\"stream\":\"copy\\n\"}\n{\"error\":\"denied\"}\n": "denied",
		"{\"stream\":\"copy\\n\"}\n":                         "without a digest",
	} {
		var progress strings.Builder
		cli = newClient(t, path+"?quiet=false", "", 200, response)
		digest, err := cli.Manifests().Push(ctx, "list", "host/repo:v1", manifest.PushOptions{Progress: &progress})
		ok := want == "" && err == nil && digest == "sha256:a" || want != "" && err != nil && strings.Contains(err.Error(), want)
		if !ok || progress.String() != "copy\n" {
			t.Errorf("digest = %q, progress = %q, error = %v", digest, progress.String(), err)
		}
	}
}
