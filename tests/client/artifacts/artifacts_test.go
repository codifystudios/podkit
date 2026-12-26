package artifacts_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/artifact"
	"github.com/codifystudios/podkit/api/types/registry"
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

const base = "/v6.2.1/libpod/artifacts/"

func TestQueries(t *testing.T) {
	ctx := context.Background()
	const one = `{"Name":"host/a:v1","Digest":"sha256:a","Manifest":{"layers":[{"size":3,"annotations":{"org.opencontainers.image.title":"f"}}]}}`

	cli := newClient(t, "GET "+base+"json", "", 200, "["+one+"]")
	list, err := cli.Artifacts().List(ctx)
	if err != nil || len(list) != 1 || list[0].Manifest.Layers[0].Size != 3 {
		t.Errorf("list = %+v, error = %v", list, err)
	}

	cli = newClient(t, "GET "+base+"host%2Fa:v1/json", "", 200, one)
	if a, err := cli.Artifacts().Inspect(ctx, "host/a:v1"); err != nil || a.Digest != "sha256:a" {
		t.Errorf("artifact = %+v, error = %v", a, err)
	}

	cli = newClient(t, "GET "+base+"a/extract?excludetitle=true&title=f", "", 200, "tar")
	body, err := cli.Artifacts().Extract(ctx, "a", artifact.ExtractOptions{Title: "f", ExcludeTitle: true})
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	if data, _ := io.ReadAll(body); string(data) != "tar" {
		t.Errorf("extract = %q", data)
	}
}

func TestAdd(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST "+base+"add?annotations=a%3D1&append=true&fileName=f&name=n", "data", 201, `{"ArtifactDigest":"sha256:a"}`)
	digest, err := cli.Artifacts().Add(ctx, "n", "f", strings.NewReader("data"),
		artifact.AddOptions{Annotations: map[string]string{"a": "1"}, Append: true})
	if err != nil || digest != "sha256:a" {
		t.Errorf("digest = %q, error = %v", digest, err)
	}
	if _, err := cli.Artifacts().Add(ctx, "n", "f", strings.NewReader(""), artifact.AddOptions{Annotations: map[string]string{"a=b": "1"}}); err == nil {
		t.Error("key with = accepted")
	}

	cli = newClient(t, "POST "+base+"local/add?fileName=f&name=n&path=%2Fsrv%2Ff", "", 201, `{"ArtifactDigest":"sha256:a"}`)
	if _, err := cli.Artifacts().AddLocal(ctx, "n", "f", "/srv/f", artifact.AddOptions{}); err != nil {
		t.Error(err)
	}
}

func TestTransfer(t *testing.T) {
	ctx := context.Background()
	want := []string{
		"POST " + base + "pull?name=host%2Fa%3Av1&retry=2&retryDelay=1s&tlsVerify=false",
		"POST " + base + "host%2Fa:v1/push?retrydelay=1s",
	}

	cli := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Method + " " + r.URL.RequestURI(); got != want[0] {
			t.Errorf("request = %s, want %s", got, want[0])
		}
		want = want[1:]
		if r.Header.Get("X-Registry-Auth") == "" {
			t.Error("credentials missing")
		}
		io.WriteString(w, `{"ArtifactDigest":"sha256:a"}`)
	})
	retry, verify, auth := uint(2), false, &registry.AuthConfig{Username: "u"}
	if _, err := cli.Artifacts().Pull(ctx, "host/a:v1", artifact.RegistryOptions{Auth: auth, Retry: &retry, RetryDelay: time.Second, TLSVerify: &verify}); err != nil {
		t.Error(err)
	}
	if _, err := cli.Artifacts().Push(ctx, "host/a:v1", artifact.RegistryOptions{Auth: auth, RetryDelay: time.Second}); err != nil {
		t.Error(err)
	}
	if _, err := cli.Artifacts().Push(ctx, "a", artifact.RegistryOptions{RetryDelay: -time.Second}); err == nil {
		t.Error("negative delay accepted")
	}
}

func TestRemove(t *testing.T) {
	ctx := context.Background()
	const response = `{"ArtifactDigests":["sha256:a"]}`

	cli := newClient(t, "DELETE "+base+"a", "", 200, response)
	if removed, err := cli.Artifacts().Remove(ctx, "a"); err != nil || len(removed) != 1 {
		t.Errorf("removed = %v, error = %v", removed, err)
	}

	cli = newClient(t, "DELETE "+base+"remove?artifacts=a&artifacts=b&ignore=true", "", 200, response)
	if _, err := cli.Artifacts().RemoveMany(ctx, []string{"a", "b"}, artifact.RemoveOptions{Ignore: true}); err != nil {
		t.Error(err)
	}

	cli = newClient(t, "", "", 200, "")
	for _, opts := range []artifact.RemoveOptions{{All: true}, {}} {
		if _, err := cli.Artifacts().RemoveMany(ctx, nil, opts); err == nil {
			t.Errorf("%+v accepted", opts)
		}
	}

	cli = newClient(t, "DELETE "+base+"remove?all=true", "", 200, response)
	if _, err := cli.Artifacts().RemoveMany(ctx, nil, artifact.RemoveOptions{All: true, Confirm: true}); err != nil {
		t.Error(err)
	}
}
