# System

```go
info, err := cli.Info(ctx)
if err != nil {
	return err
}
fmt.Println(info.Host.OS, info.Host.Arch)

usage, err := cli.DiskUsage(ctx)
if err != nil {
	return err
}
fmt.Println(usage.ImagesSize)
```

## Clean up

`SystemPrune` deletes stopped containers, unused pods and networks and dangling
images. Destructive calls need `Confirm`:

```go
report, err := cli.SystemPrune(ctx, system.PruneOptions{Confirm: true})
if err != nil {
	return err
}
fmt.Println(report.ReclaimedSpace)
```

Volumes and their data are only removed with `Volumes`.

## More

`ServerVersion` reports the version of the service, `SystemCheck` looks for
damaged storage and `AutoUpdate` updates containers that are labelled for it.
