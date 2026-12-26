# Exec

Running a process in a running container takes three steps: create a session,
attach to it and read the exit code.

```go
id, err := cli.ExecCreate(ctx, "web", exec.CreateOptions{
	Cmd:          []string{"ls", "/etc"},
	AttachStdout: true,
	AttachStderr: true,
})
if err != nil {
	return err
}

conn, err := cli.ExecAttach(ctx, id, exec.StartOptions{})
if err != nil {
	return err
}
defer conn.Close()

if _, err := stdcopy.StdCopy(os.Stdout, os.Stderr, conn); err != nil {
	return err
}

session, err := cli.ExecInspect(ctx, id)
if err != nil {
	return err
}
fmt.Println(session.ExitCode)
```

With `Tty` the output is not multiplexed and is copied with `io.Copy`. Input is
written to the connection when `AttachStdin` is set, and `CloseWrite` ends it.
`ExecStart` runs a session without attaching.
