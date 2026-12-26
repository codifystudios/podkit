package secrets_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/secret"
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

const base = "/v6.2.1/libpod/secrets/"

func TestSecrets(t *testing.T) {
	ctx := context.Background()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := base + "create?driver=file&driveropts=%7B%22a%22%3A%22b%22%7D&ignore=true&labels=%7B%22k%22%3A%22v%22%7D&name=key&replace=true"
		if got := r.URL.RequestURI(); got != want {
			t.Errorf("request = %s", got)
		}
		if body, _ := io.ReadAll(r.Body); string(body) != "\x00\xffraw\n" {
			t.Errorf("body was changed: %d bytes", len(body))
		}
		io.WriteString(w, `{"ID":"abc"}`)
	}))
	t.Cleanup(server.Close)
	cli, err := client.New(client.WithHost(server.URL), client.WithVersion("6.2.1"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })

	id, err := cli.Secrets().Create(ctx, "key", []byte("\x00\xffraw\n"), secret.CreateOptions{
		Driver: "file", DriverOpts: map[string]string{"a": "b"}, Labels: map[string]string{"k": "v"},
		Replace: true, Ignore: true,
	})
	if err != nil || id != "abc" {
		t.Errorf("id = %q, error = %v", id, err)
	}

	f := filters.New()
	f.Add("name", "key")
	cli = newClient(t, "GET "+base+"json?filters=%7B%22name%22%3A%5B%22key%22%5D%7D", "", 200,
		`[{"ID":"abc","Spec":{"Name":"key","Driver":{"Name":"file"}}}]`)
	list, err := cli.Secrets().List(ctx, secret.ListOptions{Filters: f})
	if err != nil || len(list) != 1 || list[0].Spec.Driver.Name != "file" {
		t.Errorf("list = %+v, error = %v", list, err)
	}

	cli = newClient(t, "GET "+base+"key/json", "", 200, `{"ID":"abc"}`)
	if d, err := cli.Secrets().Inspect(ctx, "key", secret.InspectOptions{}); err != nil || d.ID != "abc" || d.Value != "" {
		t.Errorf("inspect id = %q, error = %v", d.ID, err)
	}
	cli = newClient(t, "GET "+base+"key/json?showsecret=true", "", 200, `{"ID":"abc","SecretData":"s"}`)
	if d, err := cli.Secrets().Inspect(ctx, "key", secret.InspectOptions{ShowValue: true}); err != nil || d.Value != "s" {
		t.Errorf("value missing, error = %v", err)
	}

	for status, want := range map[int]bool{204: true, 404: false} {
		cli = newClient(t, "GET "+base+"key/exists", "", status, "")
		if ok, err := cli.Secrets().Exists(ctx, "key"); err != nil || ok != want {
			t.Errorf("exists(%d) = %v, %v", status, ok, err)
		}
	}

	cli = newClient(t, "DELETE /v6.2.1/libpod/secrets/key", "", 204, "")
	if err := cli.Secrets().Remove(ctx, "key"); err != nil {
		t.Error(err)
	}
	if _, err := cli.Secrets().Create(ctx, "", nil, secret.CreateOptions{}); err == nil || !strings.Contains(err.Error(), "name") {
		t.Errorf("empty name: %v", err)
	}
}
