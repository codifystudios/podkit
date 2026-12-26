# Roadmap

Podkit is a native Go SDK for the Podman Libpod API. The core stays on the
standard library, and nothing depends on the Podman CLI or the Docker
compatibility API.

Issues and progress are tracked in the
[milestones](https://github.com/codifystudios/podkit/milestones).

## Done

| Area | Content |
| --- | --- |
| Libpod API | All endpoint families, listed in [docs/COVERAGE.md](docs/COVERAGE.md) |
| Connections | Unix socket, HTTP, TLS and SSH, API version negotiation |
| Compose | Loader and engine in a module of its own, see [docs/COMPOSE.md](docs/COMPOSE.md) |
| Workflows | `pkg/workflow`; dependencies, health, recreation and cleanup are part of Compose |
| Quality | Tests against Podman 5.8 and 6.2, rootful and rootless, coverage, lint and vulnerability checks |

## Before v0.0.1

- [x] Review of the public API ([#76](https://github.com/codifystudios/podkit/issues/76))
- [x] Documentation split into guides
- [x] Tag and release notes ([#42](https://github.com/codifystudios/podkit/issues/42))

## Before v0.1.0

Tidefly starts with v0.0.1, so that these are tested against a real application.

- [ ] Streaming cancellation and long running streams
- [ ] Reconnecting event streams
- [ ] Retry and timeout behaviour
- [ ] Large payloads and concurrent use of a client
- [ ] Security review of the transports

## Before v1.0.0

The API is frozen once it has proven itself in a real application,
[Tidefly](https://github.com/tidefly-oss/tidefly-plane).

- [ ] Migrate Tidefly to Podkit
- [ ] Stability guarantees and migration notes
- [ ] Automated releases
- [ ] Platform specific compatibility notes

## Later

- Compose Specification conformance tests
- Attaching to a running Compose service
- SDKs for TypeScript and Python ([#77](https://github.com/codifystudios/podkit/issues/77))

## Not planned

- A command line tool. Podkit is a library.
- Rolling updates and rollbacks. They belong in the application on top.
- Supporting Podman releases that upstream no longer maintains.

## Definition of done

An API operation is complete with typed options and responses, `context`
support, consistent errors, contract tests, an integration test where Podman
allows one, and documented destructive effects.
