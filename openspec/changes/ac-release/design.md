## Context

- Lima 2.3.1 finds external drivers in `LIMA_DRIVERS_PATH`, then `<prefix>/libexec/lima` and
  `<prefix>/lib/lima` for each `<prefix>` of `limactl` (its `argv[0]` directory and its
  resolved path); `lib/lima` is there for Homebrew, which keeps `libexec` private
  (`pkg/usrlocal.LibexecLima`).
- Templates are read from `~/.lima/_templates` and `<prefix>/share/lima/templates`
  (`pkg/templatestore`), so templates installed next to Lima's are `template:<name>`, and
  their `base: template:docker` still resolves to Lima's.
- The driver has no version; `limactl info` does not report one for external drivers.
- The development Mac uses MacPorts' Lima (`/opt/local`); it has no Homebrew.

## Goals / Non-Goals

**Goals:** install on either arch with Homebrew or a tarball, no Go toolchain needed for the
tarball; `template:ac` works after install.

**Non-Goals:** notarized binaries; a MacPorts port or homebrew-core formula (after B9);
publishing `container` itself.

## Decisions

- **R1 — tarball relative to a prefix.** `libexec/lima/lima-driver-ac`,
  `share/lima/templates/ac*.yaml`, `share/doc/lima-driver-ac/`. Extracted into the prefix of
  `limactl` (MacPorts `/opt/local`, Lima's tarball `/usr/local`) it needs no configuration.
- **R2 — Homebrew builds from source.** The formula builds the tagged source with Go into
  `lib/lima` and installs the templates into `share/lima/templates`; a source build avoids
  Gatekeeper and signing questions for downloaded binaries, and Homebrew bottles can come later.
- **R3 — releases from CI on a tag.** A `v*` tag runs `make test dist` on a macOS runner and
  creates a draft release with the tarballs and `SHA256SUMS`; it is published after a look.
  Go cross-compiles both arches and ad-hoc signs the arm64 binary.
- **R4 — version.** `-X main.version=<tag>`; `go install ...@<tag>` falls back to the module
  version from the build info.
- **R5 — v0.x.** Lima's external driver API is experimental (D-lima-version); releases stay
  below 1.0 and each names the Lima release it was built against.

## Risks / Trade-offs

- [Binaries are not notarized; a browser download is quarantined] → install with `curl` or
  Homebrew; the README says so.
- [Homebrew's `lima` lags or is built without external driver discovery] → the tap's workflow
  installs it and checks `limactl info` lists `ac`.
