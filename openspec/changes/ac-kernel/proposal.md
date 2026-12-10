## Why

Lima forwards guest ports only on a guest kernel with `CONFIG_INET_DIAG` (lima-vm/lima#5992,
F-b0-inet-diag). Kata's kernel, which Apple's `container` installs, lacks it, and Apple will not
publish another kernel (apple/container#2632 declined: "we have to use Kata"). The kernel with it
was built and published by soylent-io/containerization; it belongs with the driver that needs it.

## What Changes

- `kernel/` (from apple/containerization by way of soylent-io/containerization, Apache-2.0
  headers kept): configs with `CONFIG_INET_DIAG`, `build.sh`, the build image, the Makefile
  (images to `_output/kernel/`).
- `.github/workflows/kernel.yml`: a tag `kernel-<version>-ac.<n>` builds arm64 and x86_64 and
  publishes a release (never latest) with one `.tar.zst` per arch and its `.sha256`.
- docs/ac.md points at this repository's kernel release.
- soylent-io/container's default kernel URL and soylent-io/containerization's kernel release
  jobs are the fork's to change (handed to the container session).

## Impact

- lima-driver-ac: `kernel/`, `.github/workflows/kernel.yml`, `docs/ac.md`, `.gitignore`.
