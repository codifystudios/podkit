package pods_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/filters"
	"github.com/codifystudios/podkit/api/types/pod"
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

const base = "/v6.2.1/libpod/pods/"

func TestCreateAndQueries(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST "+base+"create",
		`{"name":"web","shared_namespaces":["net"],"netns":{"nsmode":"bridge"},"Networks":{"front":{}},"portmappings":[{"host_port":8080,"container_port":80}],"hostadd":["a:1.2.3.4"],"pod_devices":["/dev/null"]}`,
		201, `{"Id":"abc"}`)
	id, err := cli.Pods().Create(ctx, pod.CreateSpec{
		Name: "web", SharedNamespaces: []string{"net"},
		NetNS:        &container.Namespace{Mode: "bridge"},
		Networks:     map[string]container.NetworkOptions{"front": {}},
		PortMappings: []container.PortMapping{{HostPort: 8080, ContainerPort: 80}},
		HostAdd:      []string{"a:1.2.3.4"}, Devices: []string{"/dev/null"},
	})
	if err != nil || id != "abc" {
		t.Errorf("id = %q, error = %v", id, err)
	}

	f := filters.New()
	f.Add("label", "a=1")
	cli = newClient(t, "GET "+base+"json?filters=%7B%22label%22%3A%5B%22a%3D1%22%5D%7D", "", 200,
		`[{"Id":"abc","InfraId":"i","Containers":[{"Id":"c","Names":"web-1"}]}]`)
	list, err := cli.Pods().List(ctx, pod.ListOptions{Filters: f})
	if err != nil || len(list) != 1 || list[0].InfraID != "i" || list[0].Containers[0].Name != "web-1" {
		t.Errorf("list = %+v, error = %v", list, err)
	}

	cli = newClient(t, "GET "+base+"web/json", "", 200,
		`{"Id":"abc","State":"Running","mounts":[{"Type":"bind","Source":"/a","Destination":"/b"}],"device_read_bps":[{"Path":"/dev/sda","Rate":5}],"InfraConfig":{"DNSServer":["1.1.1.1"],"PortBindings":{"80/tcp":[{"HostIp":"","HostPort":"8080"}]}}}`)
	d, err := cli.Pods().Inspect(ctx, "web")
	if err != nil || d.State != "Running" || d.InfraConfig.PortBindings["80/tcp"][0].HostPort != "8080" || d.InfraConfig.DNSServers[0] != "1.1.1.1" ||
		d.Mounts[0].Destination != "/b" || d.DeviceReadBps[0].Rate != 5 {
		t.Errorf("details = %+v, error = %v", d, err)
	}

	for status, want := range map[int]bool{204: true, 404: false} {
		cli = newClient(t, "GET "+base+"web/exists", "", status, "")
		if ok, err := cli.Pods().Exists(ctx, "web"); err != nil || ok != want {
			t.Errorf("exists(%d) = %v, %v", status, ok, err)
		}
	}
}

func TestLifecycle(t *testing.T) {
	five := uint(5)
	ctx := context.Background()

	for request, call := range map[string]func(*client.Client) error{
		"start":              func(c *client.Client) error { return c.Pods().Start(ctx, "web") },
		"stop":               func(c *client.Client) error { return c.Pods().Stop(ctx, "web", pod.StopOptions{}) },
		"stop?t=5":           func(c *client.Client) error { return c.Pods().Stop(ctx, "web", pod.StopOptions{Timeout: &five}) },
		"restart":            func(c *client.Client) error { return c.Pods().Restart(ctx, "web") },
		"pause":              func(c *client.Client) error { return c.Pods().Pause(ctx, "web") },
		"unpause":            func(c *client.Client) error { return c.Pods().Unpause(ctx, "web") },
		"kill":               func(c *client.Client) error { return c.Pods().Kill(ctx, "web", pod.KillOptions{}) },
		"kill?signal=SIGINT": func(c *client.Client) error { return c.Pods().Kill(ctx, "web", pod.KillOptions{Signal: "SIGINT"}) },
	} {
		if err := call(newClient(t, "POST "+base+"web/"+request, "", 200, `{"Errs":null,"Id":"abc"}`)); err != nil {
			t.Errorf("%s: %v", request, err)
		}
	}
}

func TestActionFailures(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		status   int
		response string
		want     string
		is       func(error) bool
	}{
		{409, `{"Errs":[{},{}],"Id":"abc"}`, "2 container(s) failed", errdefs.IsConflict},
		{409, `{"Errs":["no such command"],"Id":"abc"}`, "no such command", errdefs.IsConflict},
		{409, `{"message":"no running containers"}`, "no running containers", errdefs.IsConflict},
		{304, "", "status 304", errdefs.IsNotModified},
	} {
		cli := newClient(t, "POST "+base+"web/start", "", tc.status, tc.response)
		err := cli.Pods().Start(ctx, "web")
		if err == nil || !tc.is(err) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("status %d: error = %v, want %q", tc.status, err, tc.want)
		}
	}
}

func TestRemoveAndPrune(t *testing.T) {
	ctx := context.Background()
	timeout := uint(0)

	cli := newClient(t, "DELETE "+base+"web?force=true&timeout=0", "", 200, `{"Id":"abc","RemovedCtrs":{"b":null,"a":null}}`)
	r, err := cli.Pods().Remove(ctx, "web", pod.RemoveOptions{Force: true, Timeout: &timeout})
	if err != nil || r.ID != "abc" || strings.Join(r.Containers, ",") != "a,b" {
		t.Errorf("remove = %+v, error = %v", r, err)
	}

	cli = newClient(t, "", "", 200, "")
	if _, err := cli.Pods().Prune(ctx, pod.PruneOptions{}); err == nil {
		t.Error("prune without confirmation succeeded")
	}

	cli = newClient(t, "POST "+base+"prune", "", 200, `[{"Id":"a","Err":null},{"Id":"b","Err":{}}]`)
	reports, err := cli.Pods().Prune(ctx, pod.PruneOptions{Confirm: true})
	if len(reports) != 2 || reports[0].Error != "" || err == nil || !strings.Contains(err.Error(), `"b"`) {
		t.Errorf("prune = %+v, error = %v", reports, err)
	}
}

func TestTopAndStats(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "GET "+base+"web/top?ps_args=pid%2Cargs&stream=false", "", 200, `{"Titles":["PID"],"Processes":[["1"]]}`)
	top, err := cli.Pods().Top(ctx, "web", pod.TopOptions{Descriptors: []string{"pid", "args"}, Delay: 3})
	if err != nil || len(top.Processes) != 1 {
		t.Errorf("top = %+v, error = %v", top, err)
	}

	cli = newClient(t, "GET "+base+"web/top?stream=false", "", 200, "")
	if _, err := cli.Pods().Top(ctx, "web", pod.TopOptions{}); err != nil {
		t.Errorf("empty top: %v", err)
	}

	cli = newClient(t, "GET "+base+"stats?namesOrIDs=a&namesOrIDs=b&stream=false", "", 200, `[{"Name":"x","CPU":"1%"}]`)
	usage, err := cli.Pods().Stats(ctx, pod.StatsOptions{Pods: []string{"a", "b"}})
	if err != nil || len(usage) != 1 || usage[0].CPU != "1%" {
		t.Errorf("stats = %+v, error = %v", usage, err)
	}

	cli = newClient(t, "GET "+base+"stats?all=true&delay=2&stream=true", "", 200, "[{\"Name\":\"x\"}]\n[{\"Name\":\"y\"}]\n")
	stream, err := cli.Pods().StatsStream(ctx, pod.StatsOptions{All: true, Delay: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	for _, name := range []string{"x", "y"} {
		if s, err := stream.Next(); err != nil || s[0].Name != name {
			t.Errorf("sample = %+v, error = %v", s, err)
		}
	}
	if _, err := stream.Next(); err != io.EOF {
		t.Errorf("end = %v", err)
	}

	cli = newClient(t, "GET "+base+"web/top?delay=1&stream=true", "", 200, "")
	procs, err := cli.Pods().TopStream(ctx, "web", pod.TopOptions{Delay: 1})
	if err != nil {
		t.Fatal(err)
	}
	procs.Close()

	if _, err := cli.Pods().Stats(ctx, pod.StatsOptions{All: true, Pods: []string{"a"}}); err == nil {
		t.Error("All with Pods succeeded")
	}
}

func TestCreateResourceLimits(t *testing.T) {
	weight := uint16(500)
	swappiness := uint64(0)

	cli := newClient(t, "POST "+base+"create",
		`{"resource_limits":{"memory":{"swappiness":0},"blockIO":{"weight":500,"throttleReadBpsDevice":[{"major":8,"minor":0,"rate":1}]},"unified":{"memory.high":"1"}}}`,
		201, `{"Id":"abc"}`)
	_, err := cli.Pods().Create(context.Background(), pod.CreateSpec{ResourceLimits: &container.ResourceLimits{
		Memory:  &container.MemoryResources{Swappiness: &swappiness},
		BlockIO: &container.BlockIOResources{Weight: &weight, ReadBps: []container.DeviceThrottle{{Major: 8, Rate: 1}}},
		Unified: map[string]string{"memory.high": "1"},
	}})
	if err != nil {
		t.Error(err)
	}
}
