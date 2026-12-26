# Compose

The module `github.com/codifystudios/podkit/compose` runs Compose projects
directly on the Libpod API. It needs no `docker compose`, `podman-compose` or
Docker compatibility API.

```go
project, err := loader.Load(loader.Options{})
if err != nil {
	return err
}

engine := compose.New(cli)
if _, err := engine.Up(ctx, project, compose.UpOptions{}); err != nil {
	return err
}
_, err = engine.Down(ctx, project.Name, compose.DownOptions{})
```

The engine also offers `Start`, `Stop`, `Restart`, `Remove`, `Containers`,
`Logs`, `Exec`, `Run`, `Scale`, `Build`, `Pull` and `Push`. A loaded project
renders itself with `Config`.

## Behaviour

- Containers carry labels of their own, `io.podkit.compose.*`. Projects started
  by other Compose tools are not picked up.
- `Up` replaces a container if its settings, image or secrets changed.
  Anonymous volumes move to the new container.
- A changed definition of a network or volume is an error. Nothing that holds
  data is replaced silently.
- `Down` works from the labels alone. It keeps volumes unless asked, and never
  touches external objects.
- Private registries are reached with the credentials of the server, or with
  `Auth` in the options, keyed by registry such as `docker.io`.
- Nothing is rolled back if `Up` fails. The next run continues.
- Short image names mean Docker Hub, unless the image exists locally.
- Paths of bind mounts refer to the Podman host. Missing directories of the
  short syntax are created only for `unix://` hosts.
- Build contexts are uploaded. `.containerignore` or `.dockerignore` applies.
- Podman schedules health checks with systemd. Where that is missing, the
  engine runs them while it waits for `service_healthy`.

## Files

`compose.yaml`, `compose.yml`, `docker-compose.yaml` or `docker-compose.yml`,
with the matching `.override` file. Several files are merged. Interpolation,
`.env`, `env_file`, `include`, `extends`, profiles and `x-` fields work. The
YAML tags `!reset` and `!override` do not.

Keys that are not listed below are rejected with their name. A few are accepted
without effect, as they make no difference on a single host:

- `ports`: `name`, `app_protocol`, `mode`
- `volumes`: `consistency`
- `gpus`: `capabilities`
- `build.secrets`: `uid`, `gid`, `mode`

## Top level

| Element | Supported keys |
|---|---|
| Project | `name`, `services`, `networks`, `volumes`, `secrets`, `configs`, `include`, `version` (ignored) |
| Network | `name`, `driver`, `driver_opts`, `external`, `internal`, `enable_ipv6`, `labels`, `ipam` (`driver`, `config`: `subnet`, `gateway`, `ip_range`) |
| Volume | `name`, `driver`, `driver_opts`, `external`, `labels` |
| Secret and config | `name`, `file`, `environment`, `content`, `external`, `labels` |

Secrets and configs both become Podman secrets. Configs are mounted at
`/<name>`, secrets below `/run/secrets`.

## Services

| Area | Keys |
|---|---|
| Image | `image`, `build`, `pull_policy` (`always`, `missing`, `never`, `newer`, `build`), `platform` |
| Naming and scale | `container_name`, `profiles`, `scale`, `deploy` (`replicas`, `resources`), `extends` |
| Process | `command`, `entrypoint`, `environment`, `env_file`, `working_dir`, `user`, `group_add`, `hostname`, `tty`, `stdin_open`, `init`, `runtime` |
| Lifecycle | `restart`, `stop_signal`, `stop_grace_period`, `healthcheck`, `depends_on`, `logging`, `labels`, `annotations` |
| Network | `ports`, `expose`, `networks`, `network_mode`, `mac_address`, `dns`, `dns_search`, `dns_opt`, `extra_hosts` |
| Storage | `volumes`, `volumes_from`, `tmpfs`, `secrets`, `configs`, `shm_size`, `read_only` |
| Security | `privileged`, `cap_add`, `cap_drop`, `security_opt`, `devices`, `device_cgroup_rules`, `gpus`, `sysctls`, `ulimits` |
| Namespaces | `pid`, `ipc`, `uts`, `userns_mode`, `cgroup`, `cgroup_parent` |
| Resources | `cpus`, `cpu_shares`, `cpu_quota`, `cpu_period`, `cpuset`, `mem_limit`, `mem_reservation`, `memswap_limit`, `pids_limit`, `oom_score_adj`, `oom_kill_disable` |

| Nested element | Keys |
|---|---|
| `build` | `context`, `dockerfile`, `dockerfile_inline`, `args`, `target`, `labels`, `tags`, `no_cache`, `pull`, `platforms` (one), `additional_contexts`, `shm_size`, `network`, `cache_from`, `cache_to`, `extra_hosts`, `secrets` |
| `healthcheck` | `test`, `interval`, `timeout`, `start_period`, `start_interval`, `retries`, `disable` |
| `depends_on` | `condition`, `restart`, `required` |
| `ports` | `target`, `published`, `host_ip`, `protocol` |
| `networks` | `aliases`, `ipv4_address`, `ipv6_address`, `mac_address` |
| `env_file` | `path`, `required` |
| `logging` | `driver`, `options` |
| `ulimits` | a number, or `soft` and `hard` |
| `volumes` | `type` (`bind`, `volume`, `tmpfs`), `source`, `target`, `read_only`, `bind` (`create_host_path`, `propagation`, `selinux`), `volume` (`nocopy`, `subpath`), `tmpfs` (`size`, `mode`) |
| `secrets`, `configs` | `source`, `target`, `uid`, `gid`, `mode` |
| `gpus` | `driver` (`nvidia`), `count` (`all`), `device_ids`, `capabilities` |
| `deploy.resources` | `limits` (`cpus`, `memory`, `pids`), `reservations` (`memory`) |

## Not supported

Among others: `links`, `external_links`, `develop`, `post_start`, `pre_stop`,
`provider`, `models`, `label_file`, `domainname`, `storage_opt`,
`blkio_config`, `use_api_socket`, and the parts of `deploy` that need a cluster.

## Tested

The integration tests run against Podman 5.8, 6.1 and 6.2, and rootless with
6.2.
