# Pods

Containers of a pod share their network. Ports are published on the pod:

```go
id, err := cli.PodCreate(ctx, pod.CreateSpec{
	Name: "site",
	PortMappings: []container.PortMapping{
		{HostPort: 8080, ContainerPort: 80},
	},
})
if err != nil {
	return err
}

if _, err := cli.ContainerCreate(ctx, container.CreateSpec{
	Image: "docker.io/library/nginx:alpine",
	Pod:   id,
}); err != nil {
	return err
}

if err := cli.PodStart(ctx, id); err != nil {
	return err
}
```

`PodStop`, `PodRestart` and `PodRemove` act on all containers of the pod.
