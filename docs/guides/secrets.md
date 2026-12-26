# Secrets

A secret is stored by Podman and handed to a container as a file or as an
environment variable, so that its value is not part of the container settings.

```go
if _, err := cli.SecretCreate(ctx, "db-password", []byte(password), secret.CreateOptions{}); err != nil {
	return err
}

_, err := cli.ContainerCreate(ctx, container.CreateSpec{
	Image: "docker.io/library/postgres:alpine",
	// /run/secrets/db-password
	Secrets: []container.Secret{{Source: "db-password"}},
	// $PGPASSWORD
	SecretEnv: map[string]string{"PGPASSWORD": "db-password"},
})
```
