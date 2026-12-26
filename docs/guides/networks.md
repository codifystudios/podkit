# Networks

```go
if _, err := cli.NetworkCreate(ctx, network.CreateOptions{Name: "app"}); err != nil {
	return err
}

_, err := cli.ContainerCreate(ctx, container.CreateSpec{
	Name:     "db",
	Image:    "docker.io/library/postgres:alpine",
	Env:      map[string]string{"POSTGRES_PASSWORD": "change-me"},
	NetNS:    &container.Namespace{Mode: "bridge"},
	Networks: map[string]container.NetworkOptions{"app": {}},
})
```

Containers on the same network reach each other by name. `NetworkConnect` and
`NetworkDisconnect` change the networks of an existing container:

```go
err := cli.NetworkConnect(ctx, "app", "web", network.ConnectOptions{})
```

`NetworkRemove` fails while containers use the network, unless `Force` is set,
which removes them too.
