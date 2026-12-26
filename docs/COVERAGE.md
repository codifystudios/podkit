# Libpod API Coverage

Target: every Libpod endpoint of **Podman 6.2.1** is either implemented and tested, or excluded here with a reason.

Source: the route registrations in Podman v6.2.1 (`pkg/api/server`), cross-checked with the published Swagger specification.

| Implemented | Open | Excluded | Total |
| --- | --- | --- | --- |
| 53 | 80 | 2 | 135 |

"Implemented" means the client calls the endpoint. It does not imply that every query option is exposed.

## Counting rules

- Ping is called as `/_ping`, an alias of `/libpod/_ping`.
- Container statistics use `/libpod/containers/stats`. The per-container variant is still open.
- `/libpod/kube/play` and `/libpod/kube/generate` are aliases of `/libpod/play/kube` and `/libpod/generate/kube` and are counted once.
- `GET /libpod/networks/{name}` is an alias of `.../json` and is not counted.
- `HEAD` variants and `/libpod/swagger` are not counted.

## Excluded

| Endpoint | Reason |
| --- | --- |
| `POST /libpod/manifests/{name}/add` | Deprecated since Podman 4.0, replaced by `PUT /libpod/manifests/{name}` |
| `POST /libpod/manifests/{name}/push` | Deprecated since Podman 4.0, replaced by `POST /libpod/manifests/{name}/registry/{destination}` |

## Endpoints

### Containers

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/containers/{name}` | done |
| `GET /libpod/containers/json` | done |
| `GET /libpod/containers/{name}/archive` | [#55](https://github.com/codifystudios/podkit/issues/55) |
| `GET /libpod/containers/{name}/changes` | done |
| `GET /libpod/containers/{name}/exists` | done |
| `GET /libpod/containers/{name}/export` | done |
| `GET /libpod/containers/{name}/healthcheck` | done |
| `GET /libpod/containers/{name}/json` | done |
| `GET /libpod/containers/{name}/logs` | done |
| `GET /libpod/containers/{name}/stats` | [#58](https://github.com/codifystudios/podkit/issues/58) |
| `GET /libpod/containers/{name}/top` | done |
| `GET /libpod/containers/showmounted` | [#56](https://github.com/codifystudios/podkit/issues/56) |
| `GET /libpod/containers/stats` | done |
| `POST /libpod/commit` | [#56](https://github.com/codifystudios/podkit/issues/56) |
| `POST /libpod/containers/create` | done |
| `POST /libpod/containers/{name}/attach` | [#54](https://github.com/codifystudios/podkit/issues/54) |
| `POST /libpod/containers/{name}/checkpoint` | [#57](https://github.com/codifystudios/podkit/issues/57) |
| `POST /libpod/containers/{name}/init` | [#58](https://github.com/codifystudios/podkit/issues/58) |
| `POST /libpod/containers/{name}/kill` | done |
| `POST /libpod/containers/{name}/mount` | [#56](https://github.com/codifystudios/podkit/issues/56) |
| `POST /libpod/containers/{name}/pause` | done |
| `POST /libpod/containers/{name}/rename` | done |
| `POST /libpod/containers/{name}/resize` | [#54](https://github.com/codifystudios/podkit/issues/54) |
| `POST /libpod/containers/{name}/restart` | done |
| `POST /libpod/containers/{name}/restore` | [#57](https://github.com/codifystudios/podkit/issues/57) |
| `POST /libpod/containers/{name}/start` | done |
| `POST /libpod/containers/{name}/stop` | done |
| `POST /libpod/containers/{name}/unmount` | [#56](https://github.com/codifystudios/podkit/issues/56) |
| `POST /libpod/containers/{name}/unpause` | done |
| `POST /libpod/containers/{name}/update` | done |
| `POST /libpod/containers/{name}/wait` | done |
| `POST /libpod/containers/prune` | [#58](https://github.com/codifystudios/podkit/issues/58) |
| `PUT /libpod/containers/{name}/archive` | [#55](https://github.com/codifystudios/podkit/issues/55) |

### Exec

| Endpoint | Status |
| --- | --- |
| `GET /libpod/exec/{id}/json` | [#53](https://github.com/codifystudios/podkit/issues/53) |
| `POST /libpod/containers/{name}/exec` | [#53](https://github.com/codifystudios/podkit/issues/53) |
| `POST /libpod/exec/{id}/kill` | [#53](https://github.com/codifystudios/podkit/issues/53) |
| `POST /libpod/exec/{id}/remove` | [#53](https://github.com/codifystudios/podkit/issues/53) |
| `POST /libpod/exec/{id}/resize` | [#53](https://github.com/codifystudios/podkit/issues/53) |
| `POST /libpod/exec/{id}/start` | [#53](https://github.com/codifystudios/podkit/issues/53) |

### Images

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/images/{name}` | done |
| `DELETE /libpod/images/remove` | [#35](https://github.com/codifystudios/podkit/issues/35) |
| `GET /libpod/images/export` | done |
| `GET /libpod/images/json` | done |
| `GET /libpod/images/{name}/changes` | [#34](https://github.com/codifystudios/podkit/issues/34) |
| `GET /libpod/images/{name}/exists` | done |
| `GET /libpod/images/{name}/get` | done |
| `GET /libpod/images/{name}/history` | done |
| `GET /libpod/images/{name}/json` | done |
| `GET /libpod/images/{name}/resolve` | [#34](https://github.com/codifystudios/podkit/issues/34) |
| `GET /libpod/images/{name}/tree` | [#34](https://github.com/codifystudios/podkit/issues/34) |
| `GET /libpod/images/search` | [#34](https://github.com/codifystudios/podkit/issues/34) |
| `POST /libpod/build` | done |
| `POST /libpod/images/import` | [#35](https://github.com/codifystudios/podkit/issues/35) |
| `POST /libpod/images/load` | done |
| `POST /libpod/images/{name}/push` | done |
| `POST /libpod/images/{name}/tag` | done |
| `POST /libpod/images/{name}/untag` | done |
| `POST /libpod/images/prune` | done |
| `POST /libpod/images/pull` | done |
| `POST /libpod/images/scp/{name}` | [#36](https://github.com/codifystudios/podkit/issues/36) |
| `POST /libpod/local/build` | [#36](https://github.com/codifystudios/podkit/issues/36) |
| `POST /libpod/local/images/load` | [#36](https://github.com/codifystudios/podkit/issues/36) |

### Networks

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/networks/{name}` | done |
| `GET /libpod/networks/json` | done |
| `GET /libpod/networks/{name}/exists` | done |
| `GET /libpod/networks/{name}/json` | done |
| `POST /libpod/networks/create` | done |
| `POST /libpod/networks/{name}/connect` | done |
| `POST /libpod/networks/{name}/disconnect` | done |
| `POST /libpod/networks/{name}/update` | done |
| `POST /libpod/networks/prune` | done |

### Volumes

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/volumes/{name}` | done |
| `GET /libpod/volumes/json` | done |
| `GET /libpod/volumes/{name}/exists` | done |
| `GET /libpod/volumes/{name}/export` | done |
| `GET /libpod/volumes/{name}/json` | done |
| `POST /libpod/volumes/create` | done |
| `POST /libpod/volumes/{name}/import` | done |
| `POST /libpod/volumes/{name}/rename` | done |
| `POST /libpod/volumes/prune` | done |

### Pods

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/pods/{name}` | [#59](https://github.com/codifystudios/podkit/issues/59) |
| `GET /libpod/pods/json` | [#59](https://github.com/codifystudios/podkit/issues/59) |
| `GET /libpod/pods/{name}/exists` | [#59](https://github.com/codifystudios/podkit/issues/59) |
| `GET /libpod/pods/{name}/json` | [#59](https://github.com/codifystudios/podkit/issues/59) |
| `GET /libpod/pods/{name}/top` | [#61](https://github.com/codifystudios/podkit/issues/61) |
| `GET /libpod/pods/stats` | [#61](https://github.com/codifystudios/podkit/issues/61) |
| `POST /libpod/pods/create` | [#59](https://github.com/codifystudios/podkit/issues/59) |
| `POST /libpod/pods/{name}/kill` | [#60](https://github.com/codifystudios/podkit/issues/60) |
| `POST /libpod/pods/{name}/pause` | [#60](https://github.com/codifystudios/podkit/issues/60) |
| `POST /libpod/pods/{name}/restart` | [#60](https://github.com/codifystudios/podkit/issues/60) |
| `POST /libpod/pods/{name}/start` | [#60](https://github.com/codifystudios/podkit/issues/60) |
| `POST /libpod/pods/{name}/stop` | [#60](https://github.com/codifystudios/podkit/issues/60) |
| `POST /libpod/pods/{name}/unpause` | [#60](https://github.com/codifystudios/podkit/issues/60) |
| `POST /libpod/pods/prune` | [#59](https://github.com/codifystudios/podkit/issues/59) |

### Secrets

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/secrets/{name}` | [#62](https://github.com/codifystudios/podkit/issues/62) |
| `GET /libpod/secrets/json` | [#62](https://github.com/codifystudios/podkit/issues/62) |
| `GET /libpod/secrets/{name}/exists` | [#62](https://github.com/codifystudios/podkit/issues/62) |
| `GET /libpod/secrets/{name}/json` | [#62](https://github.com/codifystudios/podkit/issues/62) |
| `POST /libpod/secrets/create` | [#62](https://github.com/codifystudios/podkit/issues/62) |

### Manifests

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/manifests/{name}` | [#63](https://github.com/codifystudios/podkit/issues/63) |
| `GET /libpod/manifests/{name}/exists` | [#63](https://github.com/codifystudios/podkit/issues/63) |
| `GET /libpod/manifests/{name}/json` | [#63](https://github.com/codifystudios/podkit/issues/63) |
| `POST /libpod/manifests/{name}` | [#63](https://github.com/codifystudios/podkit/issues/63) |
| `POST /libpod/manifests/{name}/add` | Excluded |
| `POST /libpod/manifests/{name}/push` | Excluded |
| `POST /libpod/manifests/{name}/registry/{destination}` | [#63](https://github.com/codifystudios/podkit/issues/63) |
| `PUT /libpod/manifests/{name}` | [#63](https://github.com/codifystudios/podkit/issues/63) |

### Artifacts

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/artifacts/{name}` | [#66](https://github.com/codifystudios/podkit/issues/66) |
| `DELETE /libpod/artifacts/remove` | [#66](https://github.com/codifystudios/podkit/issues/66) |
| `GET /libpod/artifacts/json` | [#66](https://github.com/codifystudios/podkit/issues/66) |
| `GET /libpod/artifacts/{name}/extract` | [#66](https://github.com/codifystudios/podkit/issues/66) |
| `GET /libpod/artifacts/{name}/json` | [#66](https://github.com/codifystudios/podkit/issues/66) |
| `POST /libpod/artifacts/add` | [#66](https://github.com/codifystudios/podkit/issues/66) |
| `POST /libpod/artifacts/local/add` | [#66](https://github.com/codifystudios/podkit/issues/66) |
| `POST /libpod/artifacts/{name}/push` | [#66](https://github.com/codifystudios/podkit/issues/66) |
| `POST /libpod/artifacts/pull` | [#66](https://github.com/codifystudios/podkit/issues/66) |

### Quadlets

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/quadlets` | [#65](https://github.com/codifystudios/podkit/issues/65) |
| `DELETE /libpod/quadlets/{name}` | [#65](https://github.com/codifystudios/podkit/issues/65) |
| `GET /libpod/quadlets/json` | [#65](https://github.com/codifystudios/podkit/issues/65) |
| `GET /libpod/quadlets/{name}/exists` | [#65](https://github.com/codifystudios/podkit/issues/65) |
| `GET /libpod/quadlets/{name}/file` | [#65](https://github.com/codifystudios/podkit/issues/65) |
| `POST /libpod/quadlets` | [#65](https://github.com/codifystudios/podkit/issues/65) |

### Kube and systemd

| Endpoint | Status |
| --- | --- |
| `DELETE /libpod/play/kube` | [#64](https://github.com/codifystudios/podkit/issues/64) |
| `GET /libpod/generate/kube` | [#64](https://github.com/codifystudios/podkit/issues/64) |
| `GET /libpod/generate/{name}/systemd` | [#64](https://github.com/codifystudios/podkit/issues/64) |
| `POST /libpod/kube/apply` | [#64](https://github.com/codifystudios/podkit/issues/64) |
| `POST /libpod/play/kube` | [#64](https://github.com/codifystudios/podkit/issues/64) |

### System

| Endpoint | Status |
| --- | --- |
| `GET /libpod/events` | [#48](https://github.com/codifystudios/podkit/issues/48) |
| `GET /libpod/info` | [#49](https://github.com/codifystudios/podkit/issues/49) |
| `GET /libpod/_ping` | done |
| `GET /libpod/system/df` | [#50](https://github.com/codifystudios/podkit/issues/50) |
| `GET /libpod/version` | [#49](https://github.com/codifystudios/podkit/issues/49) |
| `POST /libpod/autoupdate` | [#50](https://github.com/codifystudios/podkit/issues/50) |
| `POST /libpod/system/check` | [#50](https://github.com/codifystudios/podkit/issues/50) |
| `POST /libpod/system/prune` | [#50](https://github.com/codifystudios/podkit/issues/50) |
