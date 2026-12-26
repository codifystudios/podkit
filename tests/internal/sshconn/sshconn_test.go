package sshconn_test

import (
	"context"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	. "github.com/codifystudios/podkit/internal/sshconn"
)

// TestMain lets the test binary stand in for ssh.
func TestMain(m *testing.M) {
	switch os.Getenv("FAKE_SSH") {
	case "":
		os.Exit(m.Run())
	case "echo":
		_, _ = io.Copy(os.Stdout, os.Stdin)
		_, _ = io.WriteString(os.Stdout, "end")
	case "fail":
		_, _ = io.WriteString(os.Stderr, "Host key verification failed.\n")
		os.Exit(255)
	case "hang":
		time.Sleep(time.Minute)
	}
	os.Exit(0)
}

func TestArgs(t *testing.T) {
	tests := []struct {
		host string
		opts Options
		want string
	}{
		{"ssh://example.org", Options{}, "-T -o BatchMode=yes -- example.org podman system dial-stdio"},
		{
			"ssh://core@[::1]:2222/run/user/1000/podman/podman.sock",
			Options{Identity: "/k/id", KnownHosts: "/k/known hosts"},
			`-T -o BatchMode=yes -l core -p 2222 -i /k/id -o IdentitiesOnly=yes -o UserKnownHostsFile="/k/known hosts" -- ::1 podman --url 'unix:///run/user/1000/podman/podman.sock' system dial-stdio`,
		},
		{"ssh://h/tmp/a'b;c", Options{}, `-T -o BatchMode=yes -- h podman --url 'unix:///tmp/a%27b;c' system dial-stdio`},
	}

	for _, tt := range tests {
		endpoint, err := url.Parse(tt.host)
		if err != nil {
			t.Fatal(err)
		}
		args, err := Args(endpoint, tt.opts)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(args, " "); got != tt.want {
			t.Errorf("Args(%s)\n got %s\nwant %s", tt.host, got, tt.want)
		}
	}
}

func TestArgsRejects(t *testing.T) {
	for _, endpoint := range []*url.URL{
		{Scheme: "ssh"},
		{Scheme: "ssh", Host: "-oProxyCommand=x"},
		{Scheme: "ssh", Host: "h", User: url.User("-x")},
		{Scheme: "ssh", Host: "h", User: url.UserPassword("u", "secret")},
	} {
		if _, err := Args(endpoint, Options{}); err == nil {
			t.Errorf("%v accepted", endpoint)
		}
	}
	quoted := Options{KnownHosts: `a"b`}
	if _, err := Args(&url.URL{Scheme: "ssh", Host: "h"}, quoted); err == nil {
		t.Error("quote in known hosts path accepted")
	}
}

func dial(t *testing.T, mode string) net.Conn {
	t.Helper()

	if runtime.GOOS == "windows" {
		t.Skip("needs symlinks")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(self, filepath.Join(dir, "ssh")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("FAKE_SSH", mode)

	ctx, cancel := context.WithCancel(context.Background())
	c, err := Dialer([]string{"host"})(ctx, "tcp", "localhost:80")
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestHalfClose(t *testing.T) {
	c := dial(t, "echo")

	if _, err := io.WriteString(c, "data "); err != nil {
		t.Fatal(err)
	}
	if err := c.(interface{ CloseWrite() error }).CloseWrite(); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(c)
	if err != nil || string(got) != "data end" {
		t.Fatalf("read %q, %v", got, err)
	}
}

func TestErrorOutput(t *testing.T) {
	c := dial(t, "fail")

	_, err := io.ReadAll(c)
	if err == nil || !strings.Contains(err.Error(), "Host key verification failed") {
		t.Fatalf("error = %v", err)
	}
}

func TestCloseStopsProcess(t *testing.T) {
	c := dial(t, "hang")

	read := make(chan error, 1)
	go func() {
		_, err := c.Read(make([]byte, 1))
		read <- err
	}()

	start := time.Now()
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("close took %v", d)
	}
	select {
	case <-read:
	case <-time.After(5 * time.Second):
		t.Fatal("read still blocked")
	}
}
