# Volumes

```go
if _, err := cli.VolumeCreate(ctx, volume.CreateOptions{Name: "data"}); err != nil {
	return err
}

_, err := cli.ContainerCreate(ctx, container.CreateSpec{
	Name:    "app",
	Image:   "docker.io/library/alpine:latest",
	Volumes: []container.NamedVolume{{Name: "data", Dest: "/var/lib/data"}},
})
```

A directory of the Podman host is a mount:

```go
spec := container.CreateSpec{
	Image: "docker.io/library/alpine:latest",
	Mounts: []container.MountSpec{
		{Type: "bind", Source: "/srv/www", Destination: "/www", Options: []string{"ro"}},
	},
}
```

`VolumeExport` returns the content of a volume as a tar archive, `VolumeImport`
writes one back.
