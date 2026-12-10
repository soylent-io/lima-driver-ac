## Why

Block B8 of `openspec/reference/ac-driver/README.md`: the driver is used from a checkout with
`LIMA_DRIVERS_PATH`. Users need a binary for their Mac, installed where Lima finds it, and the
templates reachable as `template:ac`; B9 (upstream) and B10 (Colima) point at a release.

## What Changes

- `lima-driver-ac --version`; the version is stamped at build (repository: lima-driver-ac).
- `make dist`: one tarball per arch (`darwin/amd64`, `darwin/arm64`) laid out below a prefix,
  with `SHA256SUMS`; `make install` also installs the templates.
- `.github/workflows/release.yml`: a `v*` tag builds the tarballs and drafts a GitHub release.
- Homebrew tap `soylent-io/homebrew-tap` with `Formula/lima-driver-ac.rb` (repository:
  homebrew-tap), checked by its own workflow on a macOS runner.
- README: install with Homebrew, a tarball (MacPorts or `/usr/local`), or `LIMA_DRIVERS_PATH`.
- The driver fills its defaults in `Configure` (F-b8-configure), so `mountType` is optional.
- CI: tests and lint on Intel and Apple silicon runners.
- Release v0.1.0.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ac-driver`: released binaries; installed templates.

## Impact

- lima-driver-ac: `cmd/lima-driver-ac`, `Makefile`, `.github/workflows/`, `README.md`.
- New repository soylent-io/homebrew-tap.
