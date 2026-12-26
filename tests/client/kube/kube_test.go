package kube_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/kube"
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

func TestPlay(t *testing.T) {
	ctx := context.Background()

	cli := serve(t, func(w http.ResponseWriter, r *http.Request) {
		want := "/v6.2.1/libpod/play/kube?labels=%7B%22a%22%3A%22b%22%7D&network=n&replace=true&start=false"
		if got := r.Method + " " + r.URL.RequestURI(); got != "POST "+want {
			t.Errorf("request = %s", got)
		}
		if r.Header.Get("Content-Type") != "application/yaml" || r.Header.Get("X-Registry-Auth") == "" {
			t.Errorf("headers = %v", r.Header)
		}
		if body, _ := io.ReadAll(r.Body); string(body) != "kind: Pod" {
			t.Errorf("body = %s", body)
		}
		io.WriteString(w, `{"Pods":[{"ID":"p","ContainerErrors":["no such command"]}]}`)
	})
	start := false
	report, err := cli.Kube().Play(ctx, strings.NewReader("kind: Pod"), kube.PlayOptions{
		Labels: map[string]string{"a": "b"}, Networks: []string{"n"}, Replace: true, Start: &start,
		Auth: &registry.AuthConfig{Username: "u"},
	})
	if len(report.Pods) != 1 || err == nil || !strings.Contains(err.Error(), "no such command") {
		t.Errorf("report = %+v, error = %v", report, err)
	}

	cli = serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/x-tar" {
			t.Errorf("content type = %s", r.Header.Get("Content-Type"))
		}
		io.WriteString(w, `{}`)
	})
	if _, err := cli.Kube().PlayArchive(ctx, strings.NewReader("tar"), kube.PlayOptions{}); err != nil {
		t.Error(err)
	}
}

func TestDownAndApply(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "DELETE /v6.2.1/libpod/play/kube?force=true", "kind: Pod", 200,
		`{"StopReport":[{"Id":"p","Errs":null}],"RmReport":[{"Id":"p","Err":null,"RemovedCtrs":{"c":null}}],"VolumeRmReport":[{"Id":"v","Err":{}},{"Id":"d","Err":null},{"Id":"d","Err":"no such volume"}],"SecretRmReport":[{"ID":"s","Err":null}]}`)
	report, err := cli.Kube().Down(ctx, strings.NewReader("kind: Pod"), kube.DownOptions{Force: true})
	if len(report.StoppedPods) != 1 || len(report.RemovedPods) != 1 || len(report.RemovedSecrets) != 1 || len(report.RemovedVolumes) != 1 {
		t.Errorf("report = %+v", report)
	}
	if err == nil || !strings.Contains(err.Error(), "remove volume v") || strings.Contains(err.Error(), "no such") {
		t.Errorf("error = %v", err)
	}

	cli = newClient(t, "POST /v6.2.1/libpod/kube/apply?kubeconfig=%2Fk&namespace=ns", "kind: Pod", 200, "Deployed!")
	if err := cli.Kube().Apply(ctx, strings.NewReader("kind: Pod"), kube.ApplyOptions{Kubeconfig: "/k", Namespace: "ns"}); err != nil {
		t.Error(err)
	}
}
