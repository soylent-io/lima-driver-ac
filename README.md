# lima-driver-ac

A [Lima](https://lima-vm.io) external VM driver that runs a Lima instance as an
[Apple container](https://github.com/apple/container) (`vmType: ac`). On Intel Macs it uses
the [soylent-io/container](https://github.com/soylent-io/container) fork.

**Status:** planning. No code yet. The plan is in
[`openspec/reference/ac-driver/`](openspec/reference/ac-driver/README.md), and the first block
is [`openspec/changes/ac-spike/`](openspec/changes/ac-spike/).

This builds on the Apple Container driver by Anders F Björklund
([lima#3839](https://github.com/lima-vm/lima/pull/3839)) and its rework by Nachiket Roy
([lima#5279](https://github.com/lima-vm/lima/pull/5279)); see
[lima#3788](https://github.com/lima-vm/lima/issues/3788).

## License

Apache-2.0, as Lima.
