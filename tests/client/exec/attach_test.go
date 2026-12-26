package exec_test

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/codifystudios/podkit/api/types/exec"
	"github.com/codifystudios/podkit/client"
)

func upgrade(t *testing.T, network string, serve func(net.Conn, *bufio.Reader)) *client.Client {
	t.Helper()

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") != "tcp" || r.Header.Get("Connection") != "Upgrade" {
			t.Errorf("headers = %v", r.Header)
		}
		body, _ := io.ReadAll(r.Body)
		if got := string(body); got != `{"Detach":false,"Tty":false}` {
			t.Errorf("body = %s", got)
		}
		conn, buf, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		serve(conn, buf.Reader)
	}))

	var host string
	if network == "unix" {
		sock := filepath.Join(t.TempDir(), "p.sock")
		l, err := net.Listen("unix", sock)
		if err != nil {
			t.Fatal(err)
		}
		server.Listener.Close()
		server.Listener = l
		host = "unix://" + sock
	}
	server.Start()
	t.Cleanup(server.Close)
	if host == "" {
		host = "tcp://" + server.Listener.Addr().String()
	}

	cli, err := client.New(client.WithHost(host), client.WithVersion("6.2.1"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	return cli
}

const switching = "HTTP/1.1 101 UPGRADED\r\nConnection: Upgrade\r\nUpgrade: tcp\r\n\r\n"

func TestAttachHalfClose(t *testing.T) {
	for _, network := range []string{"unix", "tcp"} {
		t.Run(network, func(t *testing.T) {
			cli := upgrade(t, network, func(conn net.Conn, r *bufio.Reader) {
				io.WriteString(conn, switching+"early ")
				in, _ := io.ReadAll(r)
				io.WriteString(conn, "got "+string(in))
			})

			conn, err := cli.Exec().Attach(context.Background(), "abc", exec.StartOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()

			io.WriteString(conn, "input")
			if err := conn.CloseWrite(); err != nil {
				t.Fatal(err)
			}
			out, err := io.ReadAll(conn)
			if err != nil || string(out) != "early got input" {
				t.Errorf("output = %q, error = %v", out, err)
			}
		})
	}
}

func TestAttachCancel(t *testing.T) {
	cli := upgrade(t, "unix", func(conn net.Conn, r *bufio.Reader) {
		io.WriteString(conn, switching)
		io.ReadAll(r)
	})

	ctx, cancel := context.WithCancel(context.Background())
	conn, err := cli.Exec().Attach(ctx, "abc", exec.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	done := make(chan error, 1)
	go func() {
		_, err := conn.Read(make([]byte, 1))
		done <- err
	}()
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Error("read succeeded after cancel")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("read still blocked after cancel")
	}
}

func TestAttachRefused(t *testing.T) {
	for response, want := range map[string]string{
		"HTTP/1.1 409 Conflict\r\nContent-Length: 30\r\n\r\n" + `{"message":"not running here"}`: "not running here",
		"HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n":                                           "started detached",
	} {
		cli := upgrade(t, "tcp", func(conn net.Conn, _ *bufio.Reader) {
			io.WriteString(conn, response)
		})
		_, err := cli.Exec().Attach(context.Background(), "abc", exec.StartOptions{})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want %q", err, want)
		}
	}
}
