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
| `VolumeRename` | Podman 6.1 |
| `Digest` in `ArtifactList` | Podman 6.1 |
| `ExecKill` | Podman 6.2 |
| `OCIRuntime.Features` in `Info` | Podman 6.2 |
| `BuildContext.Archive` | Podman 5.6 |

Older servers answer a missing endpoint with a not found error.

Requests use API version 6.2.0, which Podman 5.8 accepts as well. `WithVersion` sets another one. `WithAPIVersionNegotiation` lowers it to the version of an older server and never raises it.

Not covered by the version tests: SSH, checkpoint and restore, pruning all pods, `ImageScp` and `KubeApply`. SSH was tested against Podman 6.2.1.

Run the tests yourself:

```bash
go test -tags matrix ./tests/matrix -v -timeout 20m
```

Endpoints, SSH and TLS are described in [Connections](guides/connections.md).
