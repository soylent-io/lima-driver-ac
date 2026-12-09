## ADDED Requirements

### Requirement: An ac instance has Lima's lifecycle

An `ac` instance SHALL start to READY, report `Stopped` while its container is stopped or has
no host agent, start again without being re-created, re-read its address after each start,
and on delete remove its container but not its image.

#### Scenario: Stop and start

- **WHEN** a running instance is stopped and started again
- **THEN** `limactl list` shows `Stopped` in between and READY after, with the container's new address

#### Scenario: Host agent gone

- **WHEN** the host agent of a running instance is killed
- **THEN** `limactl list` shows `Stopped`, and `limactl start` brings the instance back to READY

### Requirement: Guest ports reach the Mac

With `vmOpts.ac.kernel` naming a kernel built with `CONFIG_INET_DIAG`, a TCP port the guest
listens on SHALL be forwarded to the same port on the Mac's `127.0.0.1`, and
`host.lima.internal` SHALL resolve in the guest to an address of the Mac.

#### Scenario: Guest server

- **WHEN** a guest process listens on TCP 8091
- **THEN** `http://127.0.0.1:8091/` on the Mac reaches it within a few seconds
