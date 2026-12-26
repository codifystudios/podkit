package compose

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/api/types/exec"
	"github.com/codifystudios/podkit/compose/types"
	"github.com/codifystudios/podkit/pkg/hijack"
	"github.com/codifystudios/podkit/pkg/stdcopy"
)

// LogsOptions configures Logs.
type LogsOptions struct {
	Services []string
	// Follow keeps streaming until the containers stop or ctx ends.
	Follow     bool
	Timestamps bool
	// Tail limits the lines per container, such as "100".
	Tail  string
	Since string
}

// Logs writes the output of the containers to out, each line prefixed with the
// name of its container.
func (e *Engine) Logs(ctx context.Context, project string, opts LogsOptions, out io.Writer) error {
	found, err := e.selected(ctx, project, opts.Services)
	if err != nil {
		return err
	}

	var group sync.WaitGroup
	var lock sync.Mutex
	errs := make([]error, len(found))
	for n, i := range found {
		copyLog := func() {
			writer := &prefixed{lock: &lock, out: out, prefix: i.name + " | "}
			errs[n] = errors.Join(e.log(ctx, i.ID, opts, writer), writer.flush())
		}
		// Following needs all streams at once, otherwise they stay in order.
		if opts.Follow {
			group.Go(copyLog)
		} else {
			copyLog()
		}
	}
	group.Wait()
	return errors.Join(errs...)
}

func (e *Engine) log(ctx context.Context, id string, opts LogsOptions, out io.Writer) error {
	info, err := e.cli.Containers().Inspect(ctx, id, container.InspectOptions{})
	if err != nil {
		return err
	}
	stream, err := e.cli.Containers().Logs(ctx, id, container.LogsOptions{
		Follow: opts.Follow, Stdout: true, Stderr: true,
		Timestamps: opts.Timestamps, Tail: opts.Tail, Since: opts.Since,
	})
	if err != nil {
		return err
	}
	defer stream.Close()
	// A terminal has a single raw stream.
	if info.Config.Tty {
		_, err = io.Copy(out, stream)
	} else {
		_, err = stdcopy.StdCopy(out, out, stream)
	}
	return err
}

// prefixed writes whole lines, so that concurrent containers do not mix.
type prefixed struct {
	lock    *sync.Mutex
	out     io.Writer
	prefix  string
	partial []byte
}

func (p *prefixed) Write(data []byte) (int, error) {
	p.partial = append(p.partial, data...)
	for {
		end := bytes.IndexByte(p.partial, '\n')
		if end < 0 {
			return len(data), nil
		}
		if err := p.line(p.partial[:end+1]); err != nil {
			return 0, err
		}
		p.partial = p.partial[end+1:]
	}
}

func (p *prefixed) line(text []byte) error {
	p.lock.Lock()
	defer p.lock.Unlock()
	_, err := fmt.Fprintf(p.out, "%s%s", p.prefix, text)
	return err
}

// flush writes a last line that has no end.
func (p *prefixed) flush() error {
	if len(p.partial) == 0 {
		return nil
	}
	rest := append(p.partial, '\n')
	p.partial = nil
	return p.line(rest)
}

// IO connects a process to the caller. Nil streams are not attached.
type IO struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// copy moves the data of a session until the process ends.
func (s IO) copy(conn *hijack.Conn, tty bool) error {
	if s.Stdin != nil {
		go func() {
			// The process may end before reading all of its input.
			_, _ = io.Copy(conn, s.Stdin)
			_ = conn.CloseWrite()
		}()
	}
	stdout, stderr := s.Stdout, s.Stderr
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	var err error
	if tty {
		_, err = io.Copy(stdout, conn)
	} else {
		_, err = stdcopy.StdCopy(stdout, stderr, conn)
	}
	return err
}

// ExecOptions configures Exec.
type ExecOptions struct {
	Command    []string
	Env        []string
	User       string
	WorkingDir string
	TTY        bool
	// Index selects a replica, starting at 1. Zero means the first.
	Index int
	IO
}

// Exec runs a command in a running container of a service and returns its exit
// code.
func (e *Engine) Exec(ctx context.Context, project, service string, opts ExecOptions) (int, error) {
	found, err := e.selected(ctx, project, []string{service})
	if err != nil {
		return -1, err
	}
	number := max(opts.Index, 1)
	i := slices.IndexFunc(found, func(i instance) bool { return i.number == number && !i.oneOff() })
	if i < 0 {
		return -1, fmt.Errorf("service %s has no container %d", service, number)
	}

	session, err := e.cli.Exec().Create(ctx, found[i].ID, exec.CreateOptions{
		Cmd: opts.Command, Env: opts.Env, User: opts.User, WorkingDir: opts.WorkingDir, Tty: opts.TTY,
		AttachStdin: opts.Stdin != nil, AttachStdout: true, AttachStderr: true,
	})
	if err != nil {
		return -1, err
	}
	conn, err := e.cli.Exec().Attach(ctx, session, exec.StartOptions{Tty: opts.TTY})
	if err != nil {
		return -1, err
	}
	defer conn.Close()
	if err := opts.IO.copy(conn, opts.TTY); err != nil {
		return -1, err
	}
	state, err := e.cli.Exec().Inspect(ctx, session)
	if err != nil {
		return -1, err
	}
	return state.ExitCode, nil
}

// RunOptions configures Run.
type RunOptions struct {
	// Command replaces the command of the service if not nil.
	Command    []string
	Env        map[string]string
	User       string
	WorkingDir string
	TTY        bool
	// NoDeps does not start what the service depends on.
	NoDeps bool
	// Keep leaves the container behind after it exited.
	Keep bool
	IO
	// Up applies to the dependencies.
	Up UpOptions
}

// Run runs a one-off container of a service and returns its exit code. It
// publishes no ports.
func (e *Engine) Run(ctx context.Context, p *types.Project, service string, opts RunOptions) (int, Report, error) {
	var report Report
	s, ok := p.Services[service]
	if !ok {
		return -1, report, fmt.Errorf("unknown service %q", service)
	}

	services, err := selectServices(p, []string{service})
	if err != nil {
		return -1, report, err
	}
	services = slices.DeleteFunc(services, func(name string) bool {
		return name == service || slices.Contains(joined(p.Services[name]), service)
	})
	if !opts.NoDeps && len(services) > 0 {
		up := opts.Up
		up.Services = services
		if report, err = e.Up(ctx, p, up); err != nil {
			return -1, report, err
		}
	}

	r := &run{engine: e, project: p, opts: opts.Up, report: &report}
	n, digests, err := e.prepare(ctx, p, []string{service}, &report)
	if err != nil {
		return -1, report, err
	}
	want, err := r.desired(ctx, n, digests, service)
	if err != nil {
		return -1, report, err
	}
	if !opts.NoDeps {
		if err := r.await(ctx, n, service); err != nil {
			return -1, report, err
		}
	}

	spec := want.spec
	spec.Name = p.Name + "-" + service + "-run-" + strings.ToLower(rand.Text()[:8])
	spec.Labels = maps.Clone(spec.Labels)
	spec.Labels[LabelOneOff] = strconv.FormatBool(true)
	spec.PortMappings, spec.RestartPolicy, spec.RestartRetries = nil, "", nil
	// The name of the service must keep resolving to its replicas only.
	for name, options := range spec.Networks {
		options.Aliases, options.StaticIPs, options.StaticMAC = nil, nil, ""
		spec.Networks[name] = options
	}
	if opts.Command != nil {
		spec.Command = opts.Command
	}
	maps.Copy(spec.Env, opts.Env)
	if opts.User != "" {
		spec.User = opts.User
	}
	if opts.WorkingDir != "" {
		spec.WorkDir = opts.WorkingDir
	}
	tty, stdin := opts.TTY, opts.Stdin != nil || bool(s.StdinOpen)
	spec.Terminal, spec.Stdin = &tty, &stdin

	code, err := e.oneOff(ctx, spec, opts)
	return code, report, err
}

func (e *Engine) oneOff(ctx context.Context, spec container.CreateSpec, opts RunOptions) (code int, err error) {
	created, err := e.cli.Containers().Create(ctx, spec)
	if err != nil {
		return -1, err
	}
	if !opts.Keep {
		defer func() {
			// The container goes away even if ctx was canceled.
			_, removal := e.cli.Containers().Remove(context.WithoutCancel(ctx), created.ID,
				container.RemoveOptions{Force: true, Volumes: true})
			err = errors.Join(err, removal)
		}()
	}

	// Attaching before the start loses no output.
	conn, err := e.cli.Containers().Attach(ctx, created.ID, container.AttachOptions{
		Stdin: opts.Stdin != nil, Stdout: true, Stderr: true,
	})
	if err != nil {
		return -1, err
	}
	defer conn.Close()
	if err := e.cli.Containers().Start(ctx, created.ID); err != nil {
		return -1, err
	}
	if err := opts.IO.copy(conn, opts.TTY); err != nil {
		return -1, err
	}
	status, err := e.cli.Containers().Wait(ctx, created.ID, container.WaitOptions{
		Conditions: []container.WaitCondition{container.WaitConditionExited, container.WaitConditionStopped},
	})
	return int(status), err
}
