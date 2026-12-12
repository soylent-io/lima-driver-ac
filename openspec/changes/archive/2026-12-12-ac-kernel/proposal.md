## Why

Block B11 of `openspec/reference/ac-driver/README.md`. Lima forwards guest ports only on a
guest kernel with `CONFIG_INET_DIAG` (lima-vm/lima#5992,
[F-b0-inet-diag](../../reference/ac-driver/findings.md)). Kata's kernel, which Apple's
`container` installs, lacks it, and Apple will not publish another kernel (apple/container#2632
declined: "we have to use Kata"). The kernel with it was built and published by
soylent-io/containerization; it belongs with the driver that needs it.

## What Changes

- `kernel/` (from apple/containerization by way of soylent-io/containerization, Apache-2.0
  headers kept): configs with `CONFIG_INET_DIAG`, `build.sh`, the build image, the Makefile
  (images to `_output/kernel/`).
- `.github/workflows/kernel.yml`: a tag `kernel-<version>-ac.<n>` builds arm64 and x86_64 and
  publishes a release (never latest) with one `.tar.zst` per arch and its `.sha256`.
- The driver boots this kernel by default (downloaded once, digest pinned), so no
  `container system kernel set` is needed with Apple's or the fork's `container`;
  `vmOpts.ac.kernel` sets another one, or `container` for container's default.
- soylent-io/container stays on Kata's kernel; soylent-io/containerization no longer builds
  kernels (the container session).

## Impact

- lima-driver-ac: `kernel/`, `.github/workflows/kernel.yml`, `pkg/driver/ac/` (`kernel.go`,
  `opts.go`, `ac_driver_darwin.go`), `templates/`, `hack/test-templates.sh`, `Makefile`,
  `README.md`, `docs/ac.md`, `.gitignore`.
