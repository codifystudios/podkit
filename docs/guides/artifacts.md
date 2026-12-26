# Artifacts

OCI artifacts are files that are stored and distributed like images.

```go
content := strings.NewReader("threads = 4\n")
if _, err := cli.ArtifactAdd(ctx, "registry.example.org/team/config:1", "app.conf",
	content, artifact.AddOptions{}); err != nil {
	return err
}

_, err := cli.ArtifactPush(ctx, "registry.example.org/team/config:1", artifact.RegistryOptions{})
```

`ArtifactPull` fetches one, `ArtifactExtract` returns its files as a tar stream,
and `ArtifactList`, `ArtifactInspect` and `ArtifactRemove` manage them.
