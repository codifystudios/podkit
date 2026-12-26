package generate_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/kube"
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

func TestGenerate(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "GET /v6.2.1/libpod/generate/kube?names=a&names=b&service=true&type=pod", "", 200, "kind: Pod\n")
	yaml, err := cli.Generate().Kube(ctx, []string{"a", "b"}, kube.GenerateOptions{Type: "pod", Service: true})
	if err != nil || yaml != "kind: Pod\n" {
		t.Errorf("yaml = %q, error = %v", yaml, err)
	}
	if _, err := cli.Generate().Kube(ctx, nil, kube.GenerateOptions{}); err == nil {
		t.Error("no names accepted")
	}

	empty, timeout := "", uint(0)
	cli = newClient(t, "GET /v6.2.1/libpod/generate/web/systemd?containerPrefix=&stopTimeout=0&useName=true&wants=x", "", 200, `{"web":"[Unit]"}`)
	units, err := cli.Generate().Systemd(ctx, "web", kube.SystemdOptions{
		UseName: true, ContainerPrefix: &empty, StopTimeout: &timeout, Wants: []string{"x"},
	})
	if err != nil || units["web"] != "[Unit]" {
		t.Errorf("units = %v, error = %v", units, err)
	}
}
