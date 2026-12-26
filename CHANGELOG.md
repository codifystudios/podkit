# Changelog

## 0.0.1 - 2026-12-26

First release.

### Added

- A client for the native Libpod API with flat methods such as `cli.ContainerStart`, `cli.ImagePull` and `cli.PodStop`.
- Containers, images, pods, networks, volumes, secrets, exec, manifest lists, OCI artifacts, quadlets and system events.
- Kubernetes YAML and systemd unit generation.
- Rootless and rootful sockets, SSH through the system `ssh` binary and TLS with client certificates.
- API version negotiation and typed errors.
- Stream readers in `pkg/stream` and helpers in `pkg/workflow` that pull, start and run containers in one call.
- Compose module with a loader for Compose files and an engine for `up`, `down`, `run`, `logs` and the other commands.
- Tests against Podman 5.8 and 6.2, rootful and rootless.

The core uses the standard library only.
