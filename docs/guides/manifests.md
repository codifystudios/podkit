# Manifest lists

A manifest list groups the images of one application for several platforms.

```go
if _, err := cli.ManifestCreate(ctx, "localhost/app:multi", manifest.CreateOptions{}); err != nil {
	return err
}

images := []string{"localhost/app:amd64", "localhost/app:arm64"}
if _, err := cli.ManifestAdd(ctx, "localhost/app:multi", images, manifest.AddOptions{}); err != nil {
	return err
}

_, err := cli.ManifestPush(ctx, "localhost/app:multi", "registry.example.org/team/app:1",
	manifest.PushOptions{All: true})
```

`ManifestInspect` reads a list, `ManifestAnnotate` changes its entries and
`ManifestRemove` deletes a local list.
