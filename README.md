# lima-driver-ac

A [Lima](https://lima-vm.io) external VM driver that runs a Lima instance as an
[Apple container](https://github.com/apple/container) (`vmType: ac`). On Intel Macs it uses
the [soylent-io/container](https://github.com/soylent-io/container) fork.

**Status:** experimental, macOS 26 (Intel with soylent-io/container, tested; Apple silicon with
Apple's `container`, built but untested). The plan is in
[`openspec/reference/ac-driver/`](openspec/reference/ac-driver/README.md).

## Install

Needs Lima 2.3.1 or later and `container` on `PATH`: Apple's
[`container`](https://github.com/apple/container/releases) on Apple silicon,
[soylent-io/container](https://github.com/soylent-io/container/releases) on Intel. The driver
boots its own guest kernel, which Lima's port forwarding needs (see
[docs/ac.md](docs/ac.md#guest-kernel)).

Homebrew:

```bash
brew install soylent-io/tap/lima-driver-ac
```

Or a release tarball, extracted into the prefix `limactl` is installed in (`/opt/local` for
MacPorts, `/usr/local` for the release tarball of Lima):

```bash
VERSION=v0.1.2
curl -fsSL https://github.com/soylent-io/lima-driver-ac/releases/download/$VERSION/lima-driver-ac-$VERSION-darwin-$(uname -m | sed s/x86_64/amd64/).tar.gz \
  | sudo tar -C /opt/local -xzf -
```

The tarball holds `libexec/lima/lima-driver-ac` (Lima's external driver directory) and
`share/lima/templates/ac*.yaml`. Use `curl`, not a browser, or remove the quarantine
attribute: the binary is not notarized. Lima also finds a driver anywhere through
`LIMA_DRIVERS_PATH`.

```bash
limactl info | jq .vmTypes      # lists "ac"
limactl start template:ac       # Ubuntu 26.04; also template:ac-docker and others
```

See [docs/ac.md](docs/ac.md) for the templates, images and options.

## Build

Needs Go 1.26.8 or later.

```bash
make build                      # _output/{amd64,arm64}/lima-driver-ac
make install PREFIX=/opt/local  # driver into $(PREFIX)/libexec/lima, templates into share/lima
make dist                       # dist/release: the release tarballs and SHA256SUMS
make test lint                  # golangci-lint 2.16 or later for Go 1.27
make test-templates             # Lima's template tests; boots instances
```

`make test-templates` runs Lima's own `hack/test-templates.sh` against the `ac` templates
(see `hack/test-templates.sh`). `kernel/` builds the guest kernel the driver boots; a
`kernel-<version>-ac.<n>` tag releases it (`kernel/README.md`).

Releases are built by `.github/workflows/release.yml` from a `v*` tag.

This builds on the Apple Container driver by Anders F Björklund
([lima#3839](https://github.com/lima-vm/lima/pull/3839)) and its rework by Nachiket Roy
([lima#5279](https://github.com/lima-vm/lima/pull/5279)); see
[lima#3788](https://github.com/lima-vm/lima/issues/3788).

## License

Apache-2.0, as Lima.
