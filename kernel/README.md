# Guest kernel

A Linux kernel for `ac` instances with `CONFIG_INET_DIAG`, which Lima's guest agent needs to
find listening ports (lima-vm/lima#5992). Kata's kernel, which Apple's `container` installs,
does not have it, and Apple does not publish other kernels (apple/container#2632).

The configs and build files come from Apple's
[Containerization](https://github.com/apple/containerization) `kernel/` (Apache-2.0, see the file
headers), by way of soylent-io/containerization:

- `config-arm64`, `config-x86_64`: the kernel `CONFIG_` options per arch.
- `Makefile`: the kernel version, source URL and its SHA-256 (`KSOURCE`, `KSOURCE_SHA256`), and
  where the build runs.
- `build.sh`: the build; `image/`: the build image with the cross toolchains.

## Releases

A tag `kernel-<version>-ac.<n>` (for example `kernel-6.18.67-ac.1`, where `<version>` matches
`KSOURCE`) runs `.github/workflows/kernel.yml`: it builds both arches and publishes a release
with one archive per arch, which the driver downloads (`pkg/driver/ac/kernel.go` pins the
release and digests; the `.sha256` files are for manual checks):

- `kernel-<version>-ac.<n>-arm64.tar.zst`: `vmlinux-<version>-ac.<n>` (uncompressed, as
  Virtualization.framework boots on arm64) and its config
- `kernel-<version>-ac.<n>-x86_64.tar.zst`: `vmlinuz-<version>-ac.<n>` (bzImage) and its config

The kernel source is the kernel.org tarball named by `KSOURCE`; the release notes say so.

A rebuild always gets a new tag (`-ac.<n+1>`) and a new pin in `kernel.go`: never re-upload the
assets of a released tag, because Lima's cache would then reject the changed digest for
everyone who downloaded the old one.

## Building locally

`make -C kernel TARGET_ARCH=<arm64|x86_64>` builds in a container (`LINUX_RUNNER=docker`, the
default, or `container`) and copies the image to `_output/kernel/`, for `vmOpts.ac.kernel`.
