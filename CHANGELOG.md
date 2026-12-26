# Changelog

## Unreleased

### Breaking

- The module path is now `github.com/codifystudios/podkit`.
- The duplicated flat methods on `Client` were removed. Use `cli.Containers()` and `cli.Images()`.
- All stop timeouts are `*uint`.
- `Containers().Inspect` and `Exists` take options, with `Size` and `External`.
- `Containers().Resize`, `Exec().Kill` and `Remove`, `Pods().Kill`, `Kube().Down` and `Manifests().Remove` take an options struct.
- `pod.Details` and `secret.Details` are now `pod.Inspect` and `secret.Inspect`.
- Image and build options that are off by default are `bool` instead of `*bool`.
- `Logs` without `Stdout` and `Stderr` returns both.
- Version negotiation only lowers the API version.
- Compose: `Containers`, `Start`, `Stop`, `Restart` and `Remove` take their services in options.
- `Containers().Diff` takes `container.DiffOptions`.
- `Summary.StartedAt` and `ExitedAt`, `HistoryEntry.Created` and `Event.Time` are `common.Timestamp`.
- `Summary.CreatedAt` and `StatsReport.Error` are gone.
- Compose `Restart` takes `RestartOptions`.

### Added

- The root package offers the SSH and TLS options.
- `pkg/workflow` with helpers that pull, start and run containers in one call.
- Compose module `github.com/codifystudios/podkit/compose` with a loader for Compose files and an engine for `up`, `down`, `start`, `stop`, `restart`, `rm`, `ps`, `logs`, `exec`, `run`, `scale`, `build`, `pull`, `push` and `config`.
- `container.CreateSpec` covers all settings of the server: devices, DNS, namespaces, rlimits, logging, security options and more.
- The integration tests are Go tests, run against a rootless and rootful Podman in CI, and a test keeps `docs/COVERAGE.md` in step with the client.
- Image search, resolve, tree, changes, import, batch removal, `Scp`, `BuildLocal` and `LoadLocal`.
- All remaining build options including additional build contexts, and `All`, `OS`, `Architecture` and `Variant` for push.
- Network API: `cli.Networks()`.
- Volume API: `cli.Volumes()`.
- System API: `cli.System()` with events, info, version and maintenance.
- Exec API: `cli.Exec()`, with two-way streams in `pkg/hijack`.
- Pod API: `cli.Pods()`.
- Secret API: `cli.Secrets()`, and secrets for containers through `Secrets` and `SecretEnv`.
- Manifest list API: `cli.Manifests()`.
- Kubernetes YAML: `cli.Kube()`, and YAML and systemd unit generation: `cli.Generate()`.
- Quadlet API: `cli.Quadlets()`.
- OCI artifact API: `cli.Artifacts()`.
- SSH connections through the system `ssh` binary, TLS with custom CA and client certificates, and `CONTAINER_SSHKEY`.
- Integration tests against Podman 5.8 and 6.2, rootful and rootless.
- Resource limits cover block I/O, huge pages, network, RDMA, device rules and unified cgroup settings.
- System information exposes all fields of the service.
- Containers: attach, resize, archive copy, commit, mount, checkpoint, restore, init, prune and single container usage.

### Changed

- CI lints both modules and checks them for vulnerabilities.

- The minimum Go version is 1.26.
- The default API version is 6.2.0 instead of 5.0.0.
- All tests moved to `tests/`.
- Image tag and history integration tests are written in Go.

### Fixed

- Compose accepts sizes such as `64KiB` and `1MiB`.
- `Containers().Stop` ignored the timeout.
- Attach and exec failed over HTTPS because the client negotiated HTTP/2.
