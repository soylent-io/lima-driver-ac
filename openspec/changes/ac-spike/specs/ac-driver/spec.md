## ADDED Requirements

### Requirement: A Lima instance runs as an Apple container

With `lima-driver-ac` in `LIMA_DRIVERS_PATH`, `limactl start --vm-type=ac` SHALL start a Lima
instance as an Apple `container` from a Lima-ready OCI image, and `limactl shell` SHALL open a
shell in it as the host user with passwordless `sudo` and network access, on an Intel Mac with
soylent-io/container and on an Apple silicon Mac with Apple's `container`.

#### Scenario: First start

- **WHEN** `limactl start --vm-type=ac` runs with a Lima-ready Ubuntu 24.04 image
- **THEN** the instance reaches `Running`, and `limactl shell <name> -- sudo true` succeeds
- **AND** the shell reaches the internet

#### Scenario: Stop and start again

- **WHEN** a running instance is stopped with `limactl stop` and started with `limactl start`
- **THEN** `limactl list` shows it `Stopped` in between, and it starts without being created again

#### Scenario: Delete

- **WHEN** `limactl delete` runs on a stopped instance
- **THEN** its container no longer appears in `container list --all`
