# Compatibility

## Podman versions

The integration tests run in `quay.io/podman/stable` containers against these versions of the Podman service, rootful and rootless.

| Podman | Status |
| --- | --- |
| 6.2 | Supported, the main target |
| 5.8 | Supported, with the limits below. Long-term support until June 2027 |
| Others | Not tested |

Only the current release and the [long-term support releases](https://github.com/podman-container-tools/community/blob/main/SUPPORT.md#long-term-support-lts-versions) of Podman are tested.

| Feature | Needs |
| --- | --- |
| `Volumes().Rename` | Podman 6.1 |
| `Digest` in `Artifacts().List` | Podman 6.1 |
| `Exec().Kill` | Podman 6.2 |
| `OCIRuntime.Features` in `System().Info` | Podman 6.2 |
| `BuildContext.Archive` | Podman 5.6 |

Older servers answer a missing endpoint with a not found error.

Requests use API version 6.2.0, which Podman 5.8 accepts as well. `WithVersion` sets another one. `WithAPIVersionNegotiation` lowers it to the version of an older server and never raises it.

Not covered by the version tests: SSH, checkpoint and restore, pruning all pods, `Images().Scp` and `Kube().Apply`. SSH was tested against Podman 6.2.1.

Run the tests yourself:

```bash
go test -tags matrix ./tests/matrix -v -timeout 20m
```

## Transports

| Endpoint | Notes |
| --- | --- |
| `unix:///run/user/1000/podman/podman.sock` | Local socket |
| `ssh://user@host:22/run/user/1000/podman/podman.sock` | Through the local `ssh` binary |
| `tcp://host:8888` | Unencrypted, for trusted networks only |
| `tcp://host:8888` with TLS options, `https://host:8888` | TLS |

## SSH

Podkit starts `ssh host podman system dial-stdio` for every connection, so it needs `ssh` locally and `podman` in the remote `PATH`. Without a socket path the remote default applies.

OpenSSH handles authentication, `~/.ssh/config` and host key verification. Passwords are not supported, and `ssh` never prompts, so load protected keys into an agent. `ControlMaster` in the ssh configuration avoids a new handshake for each connection.

```go
cli, err := client.New(
    client.WithHost("ssh://core@example.org/run/user/1000/podman/podman.sock"),
    client.WithSSHIdentity("/home/me/.ssh/podman"),
    client.WithSSHKnownHosts("/home/me/.ssh/known_hosts"),
)
```

## TLS

Anyone who can use the API controls the Podman host. Start the service with a client CA, so that only clients with a certificate get access:

```bash
podman system service --time=0 \
  --tls-cert=server.pem --tls-key=server.key --tls-client-ca=ca.pem \
  tcp://0.0.0.0:8888
```

```go
cli, err := client.New(
    client.WithHost("tcp://example.org:8888"),
    client.WithTLSFiles("ca.pem", "client.pem", "client.key"),
)
```

Use `WithTLSConfig` for certificates that are not stored in files. Connections use HTTP/1.1, because attach and exec upgrade the connection.
