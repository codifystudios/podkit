# Containers

## Create and start

```go
created, err := cli.ContainerCreate(ctx, container.CreateSpec{
	Name:  "web",
	Image: "docker.io/library/nginx:alpine",
	PortMappings: []container.PortMapping{
		{HostPort: 8080, ContainerPort: 80},
	},
})
if err != nil {
	return err
}

if err := cli.ContainerStart(ctx, created.ID); err != nil {
	return err
}
```

`ContainerCreate` needs a local image. `workflow.Start` pulls a missing one,
creates the container and starts it, and `workflow.Run` also waits and removes
it:

```go
code, err := workflow.Run(ctx, cli, container.CreateSpec{
	Image:   "docker.io/library/alpine:latest",
	Command: []string{"echo", "hello"},
}, workflow.RunOptions{Stdout: os.Stdout})
```

## List, stop and remove

```go
list, err := cli.ContainerList(ctx, container.ListOptions{All: true})
if err != nil {
	return err
}
for _, c := range list {
	fmt.Println(c.ID, c.Names, c.State)
}

timeout := uint(5)
if err := cli.ContainerStop(ctx, "web", container.StopOptions{Timeout: &timeout}); err != nil {
	return err
}
_, err = cli.ContainerRemove(ctx, "web", container.RemoveOptions{})
```

## Logs

Without a terminal both outputs share one stream, which `stdcopy` splits:

```go
logs, err := cli.ContainerLogs(ctx, "web", container.LogsOptions{Follow: true, Tail: "100"})
if err != nil {
	return err
}
defer logs.Close()

_, err = stdcopy.StdCopy(os.Stdout, os.Stderr, logs)
```

Cancel the context to stop following.

## Resource usage

```go
stats, err := cli.ContainerStats(ctx, container.StatsOptions{Containers: []string{"web"}})
if err != nil {
	return err
}
defer stats.Close()

report, err := stats.Next()
if err != nil {
	return err
}
for _, s := range report.Stats {
	fmt.Println(s.Name, s.CPU, s.MemUsage)
}
```

With `Stream` set, `Next` returns a new report per interval until the context is
canceled. `ContainerTop` lists the processes of a container.

## Copy files

Files move as tar archives:

```go
archive, err := cli.ContainerCopyFrom(ctx, "web", "/etc/nginx")
if err != nil {
	return err
}
defer archive.Close()

err = cli.ContainerCopyTo(ctx, "other", "/etc", archive, container.CopyOptions{})
```

## More

| Method | Effect |
| --- | --- |
| `ContainerRestart`, `ContainerKill`, `ContainerPause`, `ContainerUnpause` | Control the process |
| `ContainerWait` | Block until a state is reached, returns the exit code |
| `ContainerUpdate` | Change resource limits and the restart policy |
| `ContainerHealthCheck` | Run the health check now |
| `ContainerAttach` | Connect to the input and output of the main process |
| `ContainerCommit` | Create an image from a container |
| `ContainerExport`, `ContainerDiff` | The file system, or its changes |
| `ContainerCheckpoint`, `ContainerRestore` | Freeze and resume with CRIU |
| `ContainerPrune` | Remove stopped containers, needs `Confirm` |
