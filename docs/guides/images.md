# Images

## Pull

Pulling, pushing and building return a stream of progress reports. The
operation is complete when `Next` returns `io.EOF`; a failed one ends with an
error.

```go
pull, err := cli.ImagePull(ctx, "docker.io/library/alpine:latest", image.PullOptions{})
if err != nil {
	return err
}
defer pull.Close()

for {
	report, err := pull.Next()
	if errors.Is(err, io.EOF) {
		break
	}
	if err != nil {
		return err
	}
	fmt.Print(report.Stream)
}
```

`workflow.EnsureImage` does the same without reports, and only for a missing
image.

Credentials of a private registry go into `Auth`:

```go
opts := image.PullOptions{
	Auth: &registry.AuthConfig{Username: "me", Password: token},
}
```

## Build

`ImageBuildLocal` uploads a directory of this machine:

```go
build, err := cli.ImageBuildLocal(ctx, "./app", image.BuildOptions{
	Tags: []string{"localhost/app:1"},
})
if err != nil {
	return err
}
defer build.Close()

for {
	report, err := build.Next()
	if errors.Is(err, io.EOF) {
		break
	}
	if err != nil {
		return err
	}
	fmt.Print(report.Stream)
}
fmt.Println(build.ImageID())
```

`ImageBuild` takes a tar archive as build context instead.

## List and remove

```go
list, err := cli.ImageList(ctx, image.ListOptions{})
if err != nil {
	return err
}
for _, img := range list {
	fmt.Println(img.ID, img.RepoTags)
}

_, err = cli.ImageRemove(ctx, "localhost/app:1", image.RemoveOptions{})
```
