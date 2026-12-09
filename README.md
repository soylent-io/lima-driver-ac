# lima-driver-ac

A [Lima](https://lima-vm.io) external VM driver that runs a Lima instance as an
[Apple container](https://github.com/apple/container) (`vmType: ac`). On Intel Macs it uses
the [soylent-io/container](https://github.com/soylent-io/container) fork.

**Status:** experimental, macOS 26 (Intel with soylent-io/container; Apple silicon with
Apple's `container`). The plan is in
[`openspec/reference/ac-driver/`](openspec/reference/ac-driver/README.md).

## Build and install

Needs Go 1.26.8 or later, Lima 2.3.1, and `container` on `PATH`.

```bash
make build                      # _output/{amd64,arm64}/lima-driver-ac
make install PREFIX=/opt/local  # into $(PREFIX)/libexec/lima, next to limactl
make test lint                  # golangci-lint 2.16 or later for Go 1.27
```

Lima also finds the driver through `LIMA_DRIVERS_PATH`:

```bash
LIMA_DRIVERS_PATH=$PWD/_output/$(go env GOARCH) limactl info | jq .vmTypes
```

This builds on the Apple Container driver by Anders F Björklund
([lima#3839](https://github.com/lima-vm/lima/pull/3839)) and its rework by Nachiket Roy
([lima#5279](https://github.com/lima-vm/lima/pull/5279)); see
[lima#3788](https://github.com/lima-vm/lima/issues/3788).

## License

Apache-2.0, as Lima.
