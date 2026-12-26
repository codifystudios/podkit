# Releasing

1. `main` is green, including the Podman version matrix.
2. In `CHANGELOG.md`, rename "Unreleased" to the version and date.
3. Commit, then tag and push:

```bash
git tag -s v0.1.0 -m v0.1.0
git push origin main v0.1.0
```

4. Create the GitHub release from the changelog section.

A published Go version cannot be changed, because the module proxy keeps it. Fix mistakes in a new version.

Versions before 1.0.0 may change the API. Such changes are listed under "Breaking".

## Compose module

`compose` is a module of its own and is released after the core:

1. Tag the core as above.
2. In `compose/go.mod`, require that version and remove the `replace` line.
3. Run `go mod tidy` in `compose`, commit, then tag `compose/vX.Y.Z` and push.
4. Restore the `replace` line for development.
