# Podkit Roadmap

## Mission

Build a comprehensive, idiomatic Go SDK for the native Podman Libpod API, with predictable behavior, typed interfaces, strong test coverage and minimal dependencies.

The long-term scope includes low-level API bindings, higher-level workload management and Compose-compatible application orchestration.

## Engineering Principles

- Native Libpod API first.
- No implicit dependency on the Podman CLI.
- Idiomatic Go interfaces.
- Typed public request and response models.
- Explicit handling of destructive operations.
- Context cancellation and predictable resource ownership.
- Preserve API error and response semantics.
- Reuse shared transport and error-handling infrastructure.
- Keep the core SDK free of external Go module dependencies.
- Validate API contracts against real Podman environments.
- Document version-specific behavior and unsupported features.

Optional higher-level modules may introduce dependencies when justified, without adding them to the core SDK.

The remaining endpoint lists are development targets. Audit them against the existing implementation and supported Libpod versions before starting each milestone.

## Milestone Overview

Work is tracked in the [GitHub milestones](https://github.com/codifystudios/podkit/milestones), and endpoint status in [docs/COVERAGE.md](docs/COVERAGE.md). The phases define the execution order.

| Phase | Scope | Status |
| --- | --- | --- |
| 3 | Container API, first part | Completed |
| 4 | Image API | Completed |
| 5 | Foundation and tooling | Completed |
| 6 | Network and Volume API | Completed |
| 7 | System and events | Completed |
| 8 | Exec, attach and remaining Container API | Completed |
| 9 | Pod API | Completed |
| 10 | Secrets and manifests | Completed |
| 11 | Kube, Quadlets and artifacts | Completed |
| 12 | Remote connectivity and compatibility | Completed |
| 13 | Compose | Completed |
| 14 | Stable v1.0 | Planned |

The sections below describe the detailed scope. Their numbering predates the phases above.

## Milestone 1 — Core SDK

- [x] Core HTTP client
- [x] Unix socket transport
- [x] HTTP(S) transport
- [x] Rootless and rootful socket discovery on Linux
- [x] Environment-based configuration
- [x] API version negotiation
- [x] API version validation
- [x] Context-aware requests
- [x] Structured API errors
- [x] Error classification
- [x] Custom HTTP client support
- [x] Shared JSON streaming utilities
- [x] Multiplexed stream decoding

## Milestone 2 — Container API

### Implemented

- [x] Container creation
- [x] Container listing
- [x] Container inspection
- [x] Container existence checks
- [x] Container lifecycle management
- [x] Container wait and exit-status handling
- [x] Container rename
- [x] Container removal
- [x] Container updates
- [x] Container logs
- [x] Container statistics
- [x] Container filesystem diff
- [x] Container process inspection
- [x] Container export
- [x] Container healthchecks

### Remaining and Advanced Coverage

- [ ] Audit existing lifecycle and control endpoint coverage
- [ ] Complete remaining lifecycle operations
- [x] Container archive operations
- [x] Container filesystem copy operations
- [x] Exec session creation
- [x] Exec session inspection
- [x] Exec session startup
- [x] Exec terminal resizing
- [x] Container attach
- [x] Interactive terminal support
- [x] Container terminal resizing
- [x] Container commit
- [x] Container mounting and unmounting where supported
- [x] Checkpoint and restore where supported
- [x] Container pruning
- [ ] Complete container API contract coverage
- [ ] Complete container API integration coverage

## Milestone 3 — Image and Registry API

### Implemented

- [x] Image listing
- [x] Image inspection
- [x] Image existence checks
- [x] Registry authentication
- [x] Native image pull
- [x] Native image push
- [x] Native image build
- [x] Native image removal
- [x] Image tagging
- [x] Image untagging
- [x] Image save and archive export
- [x] Multi-image archive export
- [x] Image load
- [x] Image pruning
- [x] Image history

### Integration Coverage

- [x] Authenticated push and pull integration tests
- [x] Native build round-trip integration tests
- [x] Native image removal integration tests
- [x] Image tagging and untagging round-trip tests
- [x] Image save and load round-trip tests
- [x] Isolated image pruning integration tests
- [x] Native image history integration tests
- [ ] Extended registry authentication compatibility tests
- [ ] External-container pruning integration tests
- [ ] Persistent build-cache pruning integration tests

### Remaining Native Operations

- [x] Image search
- [x] Image import
- [x] Image filesystem changes
- [x] Image dependency tree
- [x] Image name resolution
- [x] Batch image removal
- [x] Server-side image loading
- [x] Server-side build contexts
- [x] Image SCP where supported
- [ ] Audit image mounting and unmounting API availability

### Advanced Coverage

- [x] Audit native image endpoints and supported API versions
- [x] Audit image build option coverage
- [x] Audit image pull and push option coverage
- [ ] Extended image inspection options
- [x] Complete image API contract coverage
- [ ] Complete image API integration coverage

Manifest lists, OCI image indexes and multi-architecture
workflows are tracked under Milestone 7.

## Milestone 4 — Volume API

- [ ] Typed volume options and reports
- [ ] Volume creation
- [ ] Volume listing
- [ ] Volume inspection
- [ ] Volume existence checks
- [ ] Volume removal
- [ ] Volume pruning
- [ ] Volume import and export where supported
- [ ] Driver-specific options
- [ ] Volume labels and filters
- [ ] Persistence testing
- [ ] Container volume integration tests
- [ ] Resource ownership and cleanup tests

## Milestone 5 — Network API

- [ ] Typed network options and reports
- [ ] Network creation
- [ ] Network listing
- [ ] Network inspection
- [ ] Network existence checks
- [ ] Container connection
- [ ] Container disconnection
- [ ] Network configuration updates where supported
- [ ] IPAM configuration
- [ ] Subnet and gateway configuration
- [ ] IPv4 support
- [ ] IPv6 support
- [ ] Network aliases
- [ ] DNS configuration
- [ ] Network removal
- [ ] Network pruning
- [ ] Multi-container connectivity integration tests
- [ ] Rootless networking integration tests

## Milestone 6 — Pod API

- [x] Typed pod options and reports
- [x] Pod creation
- [x] Pod listing
- [x] Pod inspection
- [x] Pod existence checks
- [x] Pod startup
- [x] Pod shutdown
- [x] Pod restart
- [x] Pod pause
- [x] Pod unpause
- [x] Pod kill
- [x] Pod statistics
- [x] Pod process inspection
- [x] Pod removal
- [x] Pod pruning
- [x] Infra container configuration
- [x] Shared namespace integration tests
- [x] Multi-container pod integration tests

## Milestone 7 — Advanced Libpod APIs

### System API

- [x] Complete system information coverage
- [x] Complete version information coverage
- [x] Streaming system events
- [x] Storage usage and disk accounting
- [x] System maintenance and pruning
- [x] System resource filtering

### Secrets API

- [x] Secret creation
- [x] Secret listing
- [x] Secret inspection
- [x] Secret existence checks
- [x] Secret removal
- [x] Secret driver options
- [x] Secret injection integration tests
- [x] Secure handling of sensitive data

### Manifest API

- [x] Manifest creation
- [x] Manifest inspection
- [x] Manifest existence checks
- [x] Manifest image addition
- [x] Manifest image removal
- [x] Manifest annotations
- [x] Manifest publishing
- [x] Manifest removal
- [ ] OCI image index support
- [ ] Multi-architecture integration tests

### Additional Native APIs

- [x] Kubernetes YAML deployment operations where exposed
- [x] Kubernetes YAML generation where exposed
- [x] Artifact management where exposed
- [x] Quadlet operations where exposed
- [x] Systemd unit generation where exposed
- [ ] Remaining supported native Libpod endpoints

## Milestone 8 — Remote Connectivity and Reliability

### Remote Connectivity

- [x] SSH transport
- [x] Remote connection configuration
- [x] SSH authentication
- [x] SSH host key verification
- [x] TLS configuration review
- [x] Custom certificate authority support
- [x] Mutual TLS configuration where applicable

### Reliability

- [ ] Streaming cancellation
- [ ] Event reconnection policies
- [ ] Explicit retry policies
- [ ] Timeout consistency
- [ ] Error-handling consistency
- [ ] Large payload testing
- [ ] Long-running stream testing
- [ ] Concurrent client usage testing
- [ ] Resource lifecycle verification

### Compatibility

- [x] Local rootless integration validation against Podman 6.2.1
- [ ] Extended rootless integration environments
- [x] Rootful integration environments
- [x] Remote Podman integration environments
- [x] Supported Podman version compatibility matrix
- [ ] Platform-specific compatibility documentation
- [x] CI-based compatibility testing

## Milestone 9 — High-Level Workload Management

- [ ] Reusable container configuration helpers
- [ ] Resource dependency graphs
- [ ] Resource ownership tracking
- [ ] Idempotent workload operations
- [ ] Workload health management
- [ ] Workload readiness management
- [ ] Explicit update policies
- [ ] Explicit recreation policies
- [ ] Explicit cleanup of owned workload resources
- [ ] Partial-failure handling
- [ ] Rollback policies

This layer will build on the native SDK rather than replace the low-level API.

## Milestone 10 — Compose Support

The goal is to support multi-service application workloads through native Compose orchestration.

### Compose Project Model

- [x] Support compose.yaml and compose.yml
- [x] Support legacy Compose filenames
- [x] Typed project configuration
- [x] Typed service configuration
- [x] Typed network configuration
- [x] Typed volume configuration
- [x] Config and secret definitions
- [x] Environment variable interpolation
- [x] Environment files
- [x] Multiple Compose files
- [x] Configuration merge semantics
- [x] Project names
- [x] Profiles
- [x] Configuration validation

### Native Compose Orchestration

- [x] Project resource planning
- [x] Service dependency graphs
- [x] Service dependency ordering
- [x] Healthcheck-based startup dependencies
- [x] Image pull integration
- [x] Image build integration
- [x] Network provisioning
- [x] Volume provisioning
- [x] Port mappings
- [x] Service discovery
- [x] Service creation
- [x] Service startup
- [x] Service shutdown
- [x] Service restart
- [x] Service removal
- [x] Service scaling
- [x] Project status
- [x] Project logs
- [x] Service execution
- [ ] Service attach
- [x] Workload recreation
- [x] Workload reconciliation
- [x] Project resource ownership
- [x] Idempotent project lifecycle management

### Planned Compose Operations

- [x] up
- [x] down
- [x] start
- [x] stop
- [x] restart
- [x] build
- [x] pull
- [x] push
- [x] ps
- [x] logs
- [x] exec
- [x] run
- [x] config
- [x] rm

### Compose Conformance and Testing

- [ ] Compose Specification conformance tests
- [x] Multi-service application integration tests
- [x] Rootless Compose workflows
- [x] Native Compose implementation coverage documentation

### Architecture

Compose support is a native orchestration layer built only on the Libpod SDK. External Compose providers and the Docker compatibility API are not used.

It lives in a separate module, so that YAML parsing and other optional dependencies never reach the standard-library-only core.

The native implementation will establish its supported Compose Specification coverage through documented capabilities and conformance tests.

## Milestone 11 — Stable SDK

### API Completeness

- [ ] Maintain a native endpoint coverage inventory
- [ ] Review all public API names and signatures
- [ ] Review public request and response models
- [ ] Document supported and unsupported options
- [ ] Complete native Libpod endpoint coverage for declared versions

### Quality Assurance

- [ ] Establish a supported Podman version policy
- [ ] Complete cross-version contract testing
- [ ] Complete cross-version integration testing
- [ ] Complete rootless and rootful testing
- [ ] Review concurrency guarantees
- [ ] Review resource lifecycle guarantees
- [ ] Complete security and transport review
- [ ] Establish regression testing requirements

### Release Engineering

- [ ] Automated CI quality gates
- [ ] Automated releases
- [ ] Semantic versioning
- [ ] Changelog maintenance
- [ ] Migration documentation
- [ ] Public API stability guarantees
- [ ] Compatibility documentation
- [ ] Publish stable v1.0.0 release

Early v0.x releases may be published before the complete roadmap is implemented.

## Definition of Done

A native API operation is considered complete when it has:

- A validated native REST API contract
- Typed request options and response models
- Correct query parameter handling
- Correct path encoding
- Context-aware execution
- Consistent API error behavior
- Correct response body lifecycle management
- Unit tests
- HTTP contract tests
- Integration tests where feasible
- Documented limitations
- Documented destructive side effects

Complete API coverage means covering the supported native Libpod endpoints of the declared compatibility versions.

It does not imply support for every Podman CLI command, platform-specific feature or future API version.

## References

- [Podman Libpod API](https://docs.podman.io/en/latest/_static/api.html)
- [Compose Specification](https://compose-spec.github.io/compose-spec/)
