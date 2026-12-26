package networks_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/network"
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

func TestList(t *testing.T) {
	cli := newClient(t, "GET /v6.2.1/libpod/networks/json", "", 200,
		`[{"name":"app","dns_enabled":true,"subnets":[{"subnet":"10.89.0.0/24","gateway":"10.89.0.1"}]}]`)

	result, err := cli.Networks().List(context.Background(), network.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || !result[0].DNSEnabled || result[0].Subnets[0].Gateway != "10.89.0.1" {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestInspectAndExists(t *testing.T) {
	cli := newClient(t, "GET /v6.2.1/libpod/networks/app/json", "", 200,
		`{"name":"app","containers":{"abc":{"name":"web"}}}`)
	result, err := cli.Networks().Inspect(context.Background(), "app")
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "app" || result.Containers["abc"].Name != "web" {
		t.Errorf("unexpected result: %+v", result)
	}

	for status, want := range map[int]bool{204: true, 404: false} {
		cli := newClient(t, "GET /v6.2.1/libpod/networks/app/exists", "", status, "")
		got, err := cli.Networks().Exists(context.Background(), "app")
		if err != nil || got != want {
			t.Errorf("Exists with status %d = %t, %v", status, got, err)
		}
	}
}

func TestCreateEnablesDNSByDefault(t *testing.T) {
	for disable, want := range map[bool]string{false: "true", true: "false"} {
		cli := newClient(t, "POST /v6.2.1/libpod/networks/create",
			`{"name":"app","ipv6_enabled":false,"internal":false,"dns_enabled":`+want+`}`,
			200, `{"name":"app"}`)

		if _, err := cli.Networks().Create(context.Background(), network.CreateOptions{Name: "app", DisableDNS: disable}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCreateConflict(t *testing.T) {
	cli := newClient(t, "POST /v6.2.1/libpod/networks/create?ignoreIfExists=true",
		`{"name":"app","ipv6_enabled":false,"internal":false,"dns_enabled":true}`,
		409, `{"message":"network already exists"}`)

	_, err := cli.Networks().Create(context.Background(), network.CreateOptions{Name: "app", IgnoreIfExists: true})
	if !errdefs.IsConflict(err) {
		t.Errorf("error = %v, want conflict", err)
	}
}

func TestUpdateConnectDisconnect(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST /v6.2.1/libpod/networks/app/update", `{"add_dns_servers":["1.1.1.1"]}`, 204, "")
	if err := cli.Networks().Update(ctx, "app", network.UpdateOptions{AddDNSServers: []string{"1.1.1.1"}}); err != nil {
		t.Fatal(err)
	}

	cli = newClient(t, "POST /v6.2.1/libpod/networks/app/connect", `{"container":"web","aliases":["api"]}`, 200, `"OK"`)
	if err := cli.Networks().Connect(ctx, "app", "web", network.ConnectOptions{Aliases: []string{"api"}}); err != nil {
		t.Fatal(err)
	}

	cli = newClient(t, "POST /v6.2.1/libpod/networks/app/disconnect", `{"Container":"web","Force":true}`, 200, `"OK"`)
	if err := cli.Networks().Disconnect(ctx, "app", "web", network.DisconnectOptions{Force: true}); err != nil {
		t.Fatal(err)
	}
}

func TestRemove(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "DELETE /v6.2.1/libpod/networks/app?force=true", "", 200, `[{"Name":"app","Err":null}]`)
	if err := cli.Networks().Remove(ctx, "app", network.RemoveOptions{Force: true}); err != nil {
		t.Fatal(err)
	}

	cli = newClient(t, "DELETE /v6.2.1/libpod/networks/app", "", 200, `[{"Name":"app","Err":{}}]`)
	if err := cli.Networks().Remove(ctx, "app", network.RemoveOptions{}); err == nil {
		t.Error("failed report was ignored")
	}
}

func TestPrune(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, `POST /v6.2.1/libpod/networks/prune?filters=%7B%22label%22%3A%5B%22a%3Db%22%5D%7D`, "", 200,
		`[{"Name":"one","Error":null},{"Name":"two","Error":{}}]`)
	reports, err := cli.Networks().Prune(ctx, network.PruneOptions{Confirm: true, Filters: filters.Args{"label": {"a=b"}}})
	if err == nil || len(reports) != 2 || reports[0].Error != "" || reports[1].Error == "" {
		t.Errorf("reports = %+v, error = %v", reports, err)
	}

	if _, err := cli.Networks().Prune(ctx, network.PruneOptions{}); err == nil {
		t.Error("prune without confirmation must fail")
	}
}
