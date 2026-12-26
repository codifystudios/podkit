# Changelog

## Unreleased

### Breaking

- The module path is now `github.com/codifystudios/podkit`.
- The duplicated flat methods on `Client` were removed. Use `cli.Containers()` and `cli.Images()`.

### Changed

- All tests moved to `tests/`.
- Image tag and history integration tests are written in Go.

### Added

- Network API: `cli.Networks()`.
- Volume API: `cli.Volumes()`.
- System API: `cli.System()` with events, info, version and maintenance.
