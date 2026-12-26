package system_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/events"
	"github.com/codifystudios/podkit/api/types/system"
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

func TestInfoVersionDiskUsage(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "GET /v6.2.1/libpod/info", "", 200,
		`{"host":{"cpus":4,"security":{"rootless":true}},"store":{"containerStore":{"running":2}}}`)
	info, err := cli.System().Info(ctx)
	if err != nil || info.Host.CPUs != 4 || !info.Host.Security.Rootless || info.Store.Containers.Running != 2 {
		t.Errorf("info = %+v, error = %v", info, err)
	}

	cli = newClient(t, "GET /v6.2.1/libpod/version", "", 200, `{"Version":"6.2.1","ApiVersion":"1.44"}`)
	v, err := cli.System().Version(ctx)
	if err != nil || v.Version != "6.2.1" || v.APIVersion != "1.44" {
		t.Errorf("version = %+v, error = %v", v, err)
	}

	cli = newClient(t, "GET /v6.2.1/libpod/system/df", "", 200, `{"ImagesSize":7,"Volumes":[{"VolumeName":"a"}]}`)
	du, err := cli.System().DiskUsage(ctx)
	if err != nil || du.ImagesSize != 7 || du.Volumes[0].VolumeName != "a" {
		t.Errorf("usage = %+v, error = %v", du, err)
	}
}

func TestEvents(t *testing.T) {
	cli := newClient(t, "GET /v6.2.1/libpod/events?since=1&stream=false", "", 200,
		`{"Type":"container","Action":"create","Actor":{"ID":"abc","Attributes":{"name":"web"}},"time":5}
{"Type":"container","Action":"start"}
`)
	stream, err := cli.System().Events(context.Background(), events.Options{Since: "1", NoStream: true})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	first, err := stream.Next()
	if err != nil || first.Actor.Attributes["name"] != "web" || first.Time.Unix() != 5 {
		t.Errorf("event = %+v, error = %v", first, err)
	}
	if second, err := stream.Next(); err != nil || second.Action != "start" {
		t.Errorf("event = %+v, error = %v", second, err)
	}
	if _, err := stream.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("error = %v, want EOF", err)
	}
}

func TestCheck(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST /v6.2.1/libpod/system/check?quick=true&repair=false&repair_lossy=false&unreferenced_layer_max_age=1h0m0s",
		"", 200, `{"Errors":true,"RemovedLayers":["a"]}`)
	report, err := cli.System().Check(ctx, system.CheckOptions{Quick: true, UnreferencedLayerMaxAge: time.Hour})
	if err != nil || !report.Errors || len(report.RemovedLayers) != 1 {
		t.Errorf("report = %+v, error = %v", report, err)
	}

	if _, err := cli.System().Check(ctx, system.CheckOptions{Repair: true}); err == nil {
		t.Error("repair without confirmation must fail")
	}
}

func TestPrune(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST /v6.2.1/libpod/system/prune?all=false&build=false&external=false&volumes=true", "", 200,
		`{"ContainerPruneReports":[{"Id":"c1","Size":3}],"VolumePruneReports":[{"Id":"v1","Err":"busy"}],
		"NetworkPruneReports":[{"Name":"n1","Error":null}],"PodPruneReport":[{"Id":"p1","Err":{}}],"ReclaimedSpace":3}`)

	report, err := cli.System().Prune(ctx, system.PruneOptions{Confirm: true, Volumes: true})
	if err == nil {
		t.Fatal("failed removals were ignored")
	}
	if report.ReclaimedSpace != 3 || report.Containers[0].Error != "" || report.Volumes[0].Error != "busy" ||
		report.Networks[0].ID != "n1" || report.Pods[0].Error == "" {
		t.Errorf("report = %+v", report)
	}

	if _, err := cli.System().Prune(ctx, system.PruneOptions{}); err == nil {
		t.Error("prune without confirmation must fail")
	}
}

func TestAutoUpdate(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST /v6.2.1/libpod/autoupdate?dryRun=true", "", 200,
		`{"Reports":[{"ContainerName":"web","Updated":"pending"}],"Errors":["boom"]}`)
	reports, err := cli.System().AutoUpdate(ctx, system.AutoUpdateOptions{DryRun: true})
	if err == nil || !strings.Contains(err.Error(), "boom") || len(reports) != 1 || reports[0].Updated != "pending" {
		t.Errorf("reports = %+v, error = %v", reports, err)
	}

	if _, err := cli.System().AutoUpdate(ctx, system.AutoUpdateOptions{}); err == nil {
		t.Error("update without confirmation must fail")
	}
}
