<p align="center">
  <img src="docs/assets/podkit.png" alt="Podkit" width="120" />
</p>

<h1 align="center">Podkit</h1>

<p align="center">
  A native Go SDK for the Podman Libpod API, with Compose support.<br />
  No Podman CLI, no Docker compatibility API, no external dependencies.
</p>

<p align="center">
  <a href="https://github.com/codifystudios/podkit/actions/workflows/ci.yml"><img src="https://github.com/codifystudios/podkit/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI" /></a>
  <a href="https://codecov.io/gh/codifystudios/podkit"><img src="https://codecov.io/gh/codifystudios/podkit/graph/badge.svg" alt="Coverage" /></a>
  <a href="https://pkg.go.dev/github.com/codifystudios/podkit"><img src="https://pkg.go.dev/badge/github.com/codifystudios/podkit.svg" alt="Go Reference" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue.svg" alt="Apache-2.0" /></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="ROADMAP.md">Roadmap</a> ·
  <a href="https://github.com/codifystudios/podkit/issues">Issues</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

> **Status:** in development, no stable release yet. The API may change before v1.0.0.

## Features

| | |
| --- | --- |
| **Libpod API** | Containers, images, pods, networks, volumes, secrets, manifests, artifacts, quadlets, Kubernetes YAML and system events ([coverage](docs/COVERAGE.md)) |
| **Compose** | `up`, `down`, `run`, `logs` and the rest as a Go library ([details](docs/COMPOSE.md)) |
| **Connections** | Rootless and rootful sockets, SSH and TLS |
| **Core** | Standard library only, typed errors, `context` everywhere |

Tested against Podman 6.2 and the long-term support release 5.8, rootful and
rootless.

## Quick start

```bash
go get github.com/codifystudios/podkit@main
systemctl --user enable --now podman.socket
```

```go
package main

import (
 "context"
 "log"
 "os"

 "github.com/codifystudios/podkit"
 "github.com/codifystudios/podkit/api/types/container"
 "github.com/codifystudios/podkit/pkg/workflow"
)

func main() {
 cli, err := podkit.New(podkit.FromEnv)
 if err != nil {
  log.Fatal(err)
 }
 defer cli.Close()

 _, err = workflow.Run(context.Background(), cli, container.CreateSpec{
  Image:   "docker.io/library/alpine:latest",
  Command: []string{"echo", "hello from podkit"},
 }, workflow.RunOptions{Stdout: os.Stdout})
 if err != nil {
  log.Fatal(err)
 }
}
```

Every action is a method of the client, such as `cli.ContainerStart`,
`cli.ImagePull` or `cli.PodStop`.

Compose is a module of its own:

```bash
go get github.com/codifystudios/podkit/compose@main
```

Access to the Podman socket is privileged access to its containers. See the
[security policy](SECURITY.md).

## Documentation

| Guide | Content |
| --- | --- |
| [Getting started](docs/guides/getting-started.md) | First program |
| [Connections](docs/guides/connections.md) | Sockets, SSH and TLS |
| [Containers](docs/guides/containers.md) | Create, run, logs and remove |
| [Images](docs/guides/images.md) | Pull, build and remove |
| [Networks](docs/guides/networks.md) · [Volumes](docs/guides/volumes.md) · [Secrets](docs/guides/secrets.md) | Resources of containers |
| [Pods](docs/guides/pods.md) | Containers that belong together |
| [Manifest lists](docs/guides/manifests.md) · [Artifacts](docs/guides/artifacts.md) | Registry content |
| [Kubernetes YAML](docs/guides/kubernetes.md) · [Quadlets](docs/guides/quadlets.md) | Pods from YAML and systemd units |
| [System](docs/guides/system.md) | Information and clean up |
| [Exec](docs/guides/exec.md) · [Events](docs/guides/events.md) · [Errors](docs/guides/errors.md) | Running systems |
| [Compose](docs/COMPOSE.md) | Usage, behaviour and supported keys |
| [Compatibility](docs/COMPATIBILITY.md) | Podman versions |
| [API coverage](docs/COVERAGE.md) | Every endpoint and its method |
| [Examples](examples/) | Runnable programs |
| [Releasing](docs/RELEASING.md) | How a version is published |
| [Changelog](CHANGELOG.md) | What changed |

## Contributing

```bash
git clone https://github.com/codifystudios/podkit.git
cd podkit
go test ./...
(cd compose && go test ./...)
```

| Directory | Content |
| --- | --- |
| `client/` | The client, one file per API family |
| `api/types/` | Request and response types |
| `pkg/` | Stream helpers and workflows |
| `compose/` | Compose loader and engine |
| `internal/` | Requests of each API, sockets and SSH |
| `tests/` | All core tests, mirroring the sources |

Tests against a real Podman:

```bash
# against the local socket, removes only what it creates
go test -tags integration ./tests/integration
(cd compose && go test -tags integration ./tests)

# all tested versions in throwaway containers
go test -tags matrix ./tests/matrix -v -timeout 20m
```

The local tests need `docker.io/library/busybox:1.37` and
`docker.io/library/registry:2`. Read [CONTRIBUTING.md](CONTRIBUTING.md) before
opening a pull request.

## License

[Apache License 2.0](LICENSE). podkit is an independent project, not affiliated
with or endorsed by the Podman project.

---

<p align="center">
  Made with ❤️ by <a href="https://github.com/codifystudios">codifyStudios</a>
</p>
