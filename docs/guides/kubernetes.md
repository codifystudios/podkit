# Kubernetes YAML

`KubePlay` runs pods from Kubernetes YAML, `KubeDown` removes them again:

```go
yaml, err := os.ReadFile("app.yaml")
if err != nil {
	return err
}

if _, err := cli.KubePlay(ctx, bytes.NewReader(yaml), kube.PlayOptions{}); err != nil {
	return err
}

_, err = cli.KubeDown(ctx, bytes.NewReader(yaml), kube.DownOptions{})
```

`KubeDown` keeps volumes unless `Force` is set.

The other direction writes YAML for existing containers, pods or volumes:

```go
out, err := cli.GenerateKube(ctx, []string{"web"}, kube.GenerateOptions{Service: true})
if err != nil {
	return err
}
fmt.Println(out)
```

`GenerateSystemd` returns systemd units, and `KubeApply` deploys YAML to a
Kubernetes cluster.
