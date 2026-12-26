# Connections

## Endpoints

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
cli, err := podkit.New(
    podkit.WithHost("ssh://core@example.org/run/user/1000/podman/podman.sock"),
    podkit.WithSSHIdentity("/home/me/.ssh/podman"),
    podkit.WithSSHKnownHosts("/home/me/.ssh/known_hosts"),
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
cli, err := podkit.New(
    podkit.WithHost("tcp://example.org:8888"),
    podkit.WithTLSFiles("ca.pem", "client.pem", "client.key"),
)
```

Use `WithTLSConfig` for certificates that are not stored in files. Connections use HTTP/1.1, because attach and exec upgrade the connection.
