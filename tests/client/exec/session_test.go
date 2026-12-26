package exec_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/api/types/exec"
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

func TestCreateAndInspect(t *testing.T) {
	ctx := context.Background()

	cli := newClient(t, "POST /v6.2.1/libpod/containers/web/exec",
		`{"Cmd":["sh"],"Env":["A=1"],"Tty":true,"AttachStdout":true,"ConsoleSize":[24,80]}`, 201, `{"Id":"abc"}`)
	id, err := cli.Exec().Create(ctx, "web", exec.CreateOptions{
		Cmd: []string{"sh"}, Env: []string{"A=1"}, Tty: true, AttachStdout: true,
		ConsoleSize: &[2]uint16{24, 80},
	})
	if err != nil || id != "abc" {
		t.Errorf("id = %q, error = %v", id, err)
	}

	cli = newClient(t, "GET /v6.2.1/libpod/exec/abc/json", "", 200, `{"ID":"abc","Running":true,"ExitCode":3}`)
	s, err := cli.Exec().Inspect(ctx, "abc")
	if err != nil || s.ID != "abc" || !s.Running || s.ExitCode != 3 {
		t.Errorf("session = %+v, error = %v", s, err)
	}
}

func TestSessionActions(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		request, body string
		call          func(*client.Client) error
	}{
		{"POST /v6.2.1/libpod/exec/abc/start", `{"Detach":true,"Tty":false}`,
			func(c *client.Client) error { return c.Exec().Start(ctx, "abc") }},
		{"POST /v6.2.1/libpod/exec/abc/resize?h=24&w=80", "",
			func(c *client.Client) error {
				return c.Exec().Resize(ctx, "abc", exec.ResizeOptions{Height: 24, Width: 80})
			}},
		{"POST /v6.2.1/libpod/exec/abc/resize?h=24&running=true&w=80", "",
			func(c *client.Client) error {
				return c.Exec().Resize(ctx, "abc", exec.ResizeOptions{Height: 24, Width: 80, IgnoreNotRunning: true})
			}},
		{"POST /v6.2.1/libpod/exec/abc/kill?signal=TERM", "",
			func(c *client.Client) error { return c.Exec().Kill(ctx, "abc", exec.KillOptions{Signal: "TERM"}) }},
		{"POST /v6.2.1/libpod/exec/abc/remove", `{"Force":true}`,
			func(c *client.Client) error { return c.Exec().Remove(ctx, "abc", exec.RemoveOptions{Force: true}) }},
	} {
		if err := tc.call(newClient(t, tc.request, tc.body, 200, "")); err != nil {
			t.Errorf("%s: %v", tc.request, err)
		}
	}
}
