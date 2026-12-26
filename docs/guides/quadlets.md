# Quadlets

Quadlets are unit files from which systemd creates and supervises containers.

```go
unit := "[Container]\nImage=docker.io/library/nginx:alpine\nPublishPort=8080:80\n"

report, err := cli.QuadletInstall(ctx, []quadlet.File{
	{Name: "web.container", Content: strings.NewReader(unit)},
}, quadlet.InstallOptions{})
if err != nil {
	return err
}
fmt.Println(report.Installed)
```

The files are installed for the user of the Podman service, which reloads
systemd. Starting the unit is up to systemd. `QuadletList`, `QuadletFile` and
`QuadletRemove` manage what is installed.
