# Getting started

```bash
go get github.com/codifystudios/podkit@main
systemctl --user enable --now podman.socket
```

```go
cli, err := podkit.New(podkit.FromEnv)
if err != nil {
	return err
}
defer cli.Close()

version, err := cli.ServerVersion(ctx)
if err != nil {
	return err
}
fmt.Println(version.Version)
```

`FromEnv` reads `CONTAINER_HOST`. Without it the client uses the local socket,
see [Connections](connections.md).

Every action is a method of the client, named after the object it works on:
`ContainerStart`, `ImagePull`, `PodStop`. Options and results are in the
packages below `api/types`. A client is safe for concurrent use.
