# Security Policy

## Supported versions

There is no release yet. Fixes go to `main`.

## Reporting a vulnerability

Report privately through
[GitHub Security Advisories](https://github.com/codifystudios/podkit/security/advisories/new),
not through issues, pull requests or discussions.

Describe the problem, the affected commit, the steps to reproduce and the
impact. Remove credentials from logs. Reports are reviewed as maintainer time
permits. Please allow time for a fix before publishing details.

## Using Podkit safely

Access to the Podman API means control over its containers and, when rootful,
over the host. Podkit adds no authorization of its own.

- Prefer rootless Podman.
- Restrict access to the socket.
- Never expose the API over TCP without TLS and client certificates.
- Do not log credentials, secrets or raw API payloads.
- Treat container settings and Compose files from others as untrusted. They can
  mount host directories and request privileges.

## Checks

CI runs `govulncheck` on every change and once a week. Dependabot keeps modules
and actions up to date.
