package images_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/client"
)

// serveOne answers one request and checks its method, path and query.
func serveOne(t *testing.T, want, response string, check func(*http.Request)) *client.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Method + " " + strings.TrimPrefix(r.URL.EscapedPath(), "/v6.2.0")
		if r.URL.RawQuery != "" {
			got += "?" + r.URL.RawQuery
		}
		if got != want {
			t.Errorf("request = %s, want %s", got, want)
		}
		if check != nil {
			check(r)
		}
		_, _ = io.WriteString(w, response)
	}))
	t.Cleanup(server.Close)

	cli, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	return cli
}

func TestSearch(t *testing.T) {
	cli := serveOne(t,
		"GET /libpod/images/search?limit=2&listTags=false&term=alpine",
		`[{"Name":"docker.io/library/alpine","Stars":5,"Official":"[OK]"}]`, nil)

	got, err := cli.Images().Search(t.Context(), "alpine", image.SearchOptions{Limit: 2})
	if err != nil || len(got) != 1 || got[0].Stars != 5 || got[0].Official != "[OK]" {
		t.Fatalf("Search() = %+v, %v", got, err)
	}
}

func TestResolveTreeChanges(t *testing.T) {
	cli := serveOne(t, "GET /libpod/images/alpine/resolve", `{"Names":["docker.io/library/alpine:latest"]}`, nil)
	names, err := cli.Images().Resolve(t.Context(), "alpine")
	if err != nil || len(names) != 1 {
		t.Fatalf("Resolve() = %v, %v", names, err)
	}

	cli = serveOne(t, "GET /libpod/images/a%2Fb/tree?whatrequires=true", `{"Tree":"x"}`, nil)
	if tree, err := cli.Images().Tree(t.Context(), "a/b", image.TreeOptions{WhatRequires: true}); err != nil {
		t.Fatal(tree, err)
	}

	cli = serveOne(t, "GET /libpod/images/a/changes?diffType=image&parent=b", `[{"Path":"/x","Kind":1}]`, nil)
	changes, err := cli.Images().Changes(t.Context(), "a", image.ChangesOptions{Parent: "b", Type: image.ChangesImage})
	if err != nil || len(changes) != 1 || changes[0].Path != "/x" {
		t.Fatalf("Changes() = %v, %v", changes, err)
	}
}

func TestImport(t *testing.T) {
	cli := serveOne(t,
		"POST /libpod/images/import?changes=CMD+sh&reference=localhost%2Fa", `{"Id":"sha256:abc"}`,
		func(r *http.Request) {
			if body, _ := io.ReadAll(r.Body); string(body) != "tar" {
				t.Errorf("body = %q", body)
			}
		})
	id, err := cli.Images().Import(t.Context(), strings.NewReader("tar"),
		image.ImportOptions{Reference: "localhost/a", Changes: []string{"CMD sh"}})
	if err != nil || id != "abc" {
		t.Fatalf("Import() = %q, %v", id, err)
	}

	for name, run := range map[string]func() error{
		"neither": func() error { _, err := cli.Images().Import(t.Context(), nil, image.ImportOptions{}); return err },
		"both": func() error {
			_, err := cli.Images().Import(t.Context(), strings.NewReader(""), image.ImportOptions{URL: "http://x"})
			return err
		},
	} {
		if run() == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestRemoveMany(t *testing.T) {
	cli := serveOne(t,
		"DELETE /libpod/images/remove?all=false&force=true&ignore=false&images=a&images=b&lookupManifest=false&noprune=false",
		`{"Deleted":["a"],"Errors":["b: in use"]}`, nil)

	got, err := cli.Images().RemoveMany(t.Context(), []string{"a", "b"}, image.RemoveManyOptions{Force: true})
	if err == nil || !strings.Contains(err.Error(), "b: in use") || len(got.Deleted) != 1 {
		t.Fatalf("RemoveMany() = %+v, %v", got, err)
	}

	for _, opts := range []image.RemoveManyOptions{{}, {All: true}} {
		if _, err := cli.Images().RemoveMany(t.Context(), nil, opts); err == nil {
			t.Errorf("%+v accepted", opts)
		}
	}
}

func TestLoadLocalAndScp(t *testing.T) {
	cli := serveOne(t, "POST /libpod/local/images/load?path=%2Ftmp%2Fa.tar", `{"Names":["a"]}`, nil)
	if report, err := cli.Images().LoadLocal(t.Context(), "/tmp/a.tar"); err != nil || len(report.Names) != 1 {
		t.Fatal(report, err)
	}

	level := 3
	cli = serveOne(t,
		"POST /libpod/images/scp/a?compressionFormat=zstd&compressionLevel=3&destination=u%40h%3A%3A&quiet=false",
		`{"Id":"a"}`, nil)
	id, err := cli.Images().Scp(t.Context(), "a", image.ScpOptions{
		Destination: "u@h::", CompressionFormat: image.CompressionFormatZstd, CompressionLevel: &level,
	})
	if err != nil || id != "a" {
		t.Fatalf("Scp() = %q, %v", id, err)
	}
}

func TestBuildSettings(t *testing.T) {
	yes, jobs := true, 2
	cli := serveOne(t, "POST /libpod/local/build?"+
		"addcaps=%5B%22NET_ADMIN%22%5D&additionalbuildcontexts=deps%3Dlocalpath%3A%2Fdeps&jobs=2&localcontextdir=%2Fsrc"+
		"&memory=1024&outputformat=application%2Fvnd.oci.image.manifest.v1%2Bjson&platform=linux%2Famd64&platform=linux%2Farm64"+
		"&retry-delay=2s&setenv=A%3D1&squash=true",
		`{"stream":"x"}`, nil)

	stream, err := cli.Images().BuildLocal(t.Context(), "/src", image.BuildOptions{
		Contexts: map[string]image.BuildContext{"deps": {Path: "/deps"}},
		BuildSettings: image.BuildSettings{
			Platforms: []string{"linux/amd64", "linux/arm64"}, AddCapabilities: []string{"NET_ADMIN"},
			Jobs: &jobs, Memory: 1024, RetryDelay: 2 * time.Second, Env: []string{"A=1"}, Squash: &yes,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	stream.Close()
}

func TestBuildUploadsContexts(t *testing.T) {
	cli := serveOne(t, "POST /libpod/build?outputformat=application%2Fvnd.oci.image.manifest.v1%2Bjson", "{}",
		func(r *http.Request) {
			reader, err := r.MultipartReader()
			if err != nil {
				t.Fatal(err)
			}
			var parts []string
			for {
				part, err := reader.NextPart()
				if err != nil {
					break
				}
				data, _ := io.ReadAll(part)
				parts = append(parts, part.FormName()+"="+string(data))
			}
			if got := strings.Join(parts, " "); got != "MainContext=main build-context-deps=extra" {
				t.Errorf("parts = %s", got)
			}
		})

	stream, err := cli.Images().Build(t.Context(), strings.NewReader("main"), image.BuildOptions{
		Contexts: map[string]image.BuildContext{"deps": {Archive: strings.NewReader("extra")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	stream.Close()

	invalid := map[string]image.BuildContext{"x": {}}
	if _, err := cli.Images().Build(t.Context(), strings.NewReader(""), image.BuildOptions{Contexts: invalid}); err == nil {
		t.Error("context without source accepted")
	}
}
