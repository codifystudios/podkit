# Contributing

Bug reports, fixes, tests, documentation and examples are welcome. Open an
issue before larger changes. The [code of conduct](CODE_OF_CONDUCT.md) applies.

## Setup

You need Go as declared in [go.mod](go.mod) or newer, and Podman for the live
tests. Fork the repository, work on a branch and open a pull request.

| Directory | Content |
| --- | --- |
| `client/` | The client, one file per API family |
| `api/types/` | Request and response types |
| `pkg/` | Stream helpers and workflows |
| `compose/` | Compose loader and engine, a module of its own |
| `internal/` | Requests of each API, sockets and SSH |
| `tests/` | All core tests, mirroring the sources |

## Checks

CI runs these, so run them before a pull request. Repeat them in `compose/` if
you changed it.

```bash
gofmt -l .
golangci-lint run ./...
go test -race ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

## Tests

Unit and contract tests use `net/http/httptest` and need no Podman.

```bash
# against the local socket, removes only what it creates
go test -tags integration -count=1 ./tests/integration
(cd compose && go test -tags integration -count=1 ./tests)

# Podman 5.8 and 6.2, rootful and rootless, in throwaway containers
go test -tags matrix ./tests/matrix -v -timeout 20m
```

The local tests need `docker.io/library/busybox:1.37` and
`docker.io/library/registry:2`.

## Code

- The core module uses the standard library only.
- Use the native Libpod API, not the Docker compatibility API.
- Operations that talk to Podman take a `context.Context`.
- Destructive operations have to be asked for explicitly.
- Exported names are documented.
- New endpoints are listed in [docs/COVERAGE.md](docs/COVERAGE.md); a test
  checks this.

## Commits

One line in the
[Conventional Commits](https://www.conventionalcommits.org) style, such as
`fix(containers): send the stop timeout`.

## Reporting bugs

Include the Podkit, Podman and Go versions, the operating system, the steps to
reproduce and what you expected. Leave out credentials.

Security problems do not go into public issues, see
[SECURITY.md](SECURITY.md).

## License

Contributions are licensed under the [Apache License 2.0](LICENSE).
