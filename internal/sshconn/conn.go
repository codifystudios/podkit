// Package sshconn reaches a remote Podman socket through the system ssh
// binary, one process per connection.
package sshconn

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Options are settings that the endpoint URL cannot carry.
type Options struct {
	Identity   string
	KnownHosts string
}

// grace is how long ssh may take to exit on its own.
const grace = 500 * time.Millisecond

// Args returns the ssh arguments for an endpoint such as
// ssh://user@host:22/run/user/1000/podman/podman.sock.
func Args(endpoint *url.URL, opts Options) ([]string, error) {
	host, user := endpoint.Hostname(), endpoint.User.Username()
	if host == "" || strings.HasPrefix(host, "-") || strings.HasPrefix(user, "-") {
		return nil, errors.New("invalid ssh endpoint")
	}
	if _, ok := endpoint.User.Password(); ok {
		return nil, errors.New("ssh passwords are not supported; use a key or an agent")
	}

	args := []string{"-T", "-o", "BatchMode=yes"}
	if user != "" {
		args = append(args, "-l", user)
	}
	if port := endpoint.Port(); port != "" {
		args = append(args, "-p", port)
	}
	if opts.Identity != "" {
		args = append(args, "-i", opts.Identity, "-o", "IdentitiesOnly=yes")
	}
	if opts.KnownHosts != "" {
		if strings.Contains(opts.KnownHosts, `"`) {
			return nil, errors.New("known hosts path must not contain quotes")
		}
		args = append(args, "-o", `UserKnownHostsFile="`+opts.KnownHosts+`"`)
	}

	args = append(args, "--", host, "podman")
	if endpoint.Path != "" && endpoint.Path != "/" {
		socket := (&url.URL{Scheme: "unix", Path: endpoint.Path}).String()
		args = append(args, "--url", quote(socket))
	}
	return append(args, "system", "dial-stdio"), nil
}

// quote protects s from the remote shell.
func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Dialer returns a dial function that runs ssh with args.
func Dialer(args []string) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, _, _ string) (net.Conn, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return start(args)
	}
}

type conn struct {
	cmd     *exec.Cmd
	in, out *os.File
	stderr  tail
	done    chan struct{}
	exit    error
	closed  atomic.Bool
	once    sync.Once
}

// start does not bind the process to the dial context, which ends before the
// connection does.
func start(args []string) (*conn, error) {
	stdin, in, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	out, stdout, err := os.Pipe()
	if err != nil {
		_ = stdin.Close()
		_ = in.Close()
		return nil, err
	}

	c := &conn{cmd: exec.Command("ssh", args...), in: in, out: out, done: make(chan struct{})}
	c.cmd.Stdin, c.cmd.Stdout, c.cmd.Stderr = stdin, stdout, &c.stderr
	c.cmd.WaitDelay = grace

	err = c.cmd.Start()
	// The child has its own copies.
	_ = stdin.Close()
	_ = stdout.Close()
	if err != nil {
		_ = in.Close()
		_ = out.Close()
		return nil, fmt.Errorf("start ssh: %w", err)
	}

	go func() {
		c.exit = c.cmd.Wait()
		close(c.done)
	}()
	return c, nil
}

func (c *conn) Read(p []byte) (int, error) {
	n, err := c.out.Read(p)
	if err != nil {
		err = c.explain(err)
	}
	return n, err
}

func (c *conn) Write(p []byte) (int, error) {
	n, err := c.in.Write(p)
	if err != nil {
		err = c.explain(err)
	}
	return n, err
}

// explain replaces a pipe error with what ssh reported.
func (c *conn) explain(err error) error {
	if c.closed.Load() {
		return err
	}
	select {
	case <-c.done:
	case <-time.After(grace):
		return err
	}
	var exit *exec.ExitError
	if !errors.As(c.exit, &exit) {
		return err
	}
	return fmt.Errorf("ssh: %w: %s", exit, c.stderr.String())
}

// CloseWrite ends the input and keeps the output readable.
func (c *conn) CloseWrite() error {
	return c.in.Close()
}

func (c *conn) Close() error {
	c.once.Do(func() {
		c.closed.Store(true)
		_ = c.in.Close()
		select {
		case <-c.done:
		case <-time.After(grace):
			_ = c.cmd.Process.Kill()
			<-c.done
		}
		_ = c.out.Close()
	})
	return nil
}

func (c *conn) LocalAddr() net.Addr  { return addr{} }
func (c *conn) RemoteAddr() net.Addr { return addr{} }

func (c *conn) SetDeadline(t time.Time) error {
	return errors.Join(c.SetReadDeadline(t), c.SetWriteDeadline(t))
}

func (c *conn) SetReadDeadline(t time.Time) error  { return c.out.SetReadDeadline(t) }
func (c *conn) SetWriteDeadline(t time.Time) error { return c.in.SetWriteDeadline(t) }

type addr struct{}

func (addr) Network() string { return "ssh" }
func (addr) String() string  { return "ssh" }

// tail keeps the end of the error output.
type tail struct {
	mu   sync.Mutex
	data []byte
}

var _ io.Writer = (*tail)(nil)

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data = append(t.data, p...)
	if n := len(t.data) - 4096; n > 0 {
		t.data = t.data[n:]
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.data))
}
