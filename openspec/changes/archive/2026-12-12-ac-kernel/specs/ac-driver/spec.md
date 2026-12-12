## MODIFIED Requirements

### Requirement: Guest ports reach the Mac

With `vmOpts.ac.kernel` unset (the driver's own guest kernel) or naming a kernel built with
`CONFIG_INET_DIAG`, a TCP port the guest listens on SHALL be forwarded to the same port on the
Mac's `127.0.0.1`, and `host.lima.internal` SHALL resolve in the guest to an address of the Mac.

#### Scenario: Guest server

- **WHEN** a guest process listens on TCP 8091
- **THEN** `http://127.0.0.1:8091/` on the Mac reaches it within a few seconds

## ADDED Requirements

### Requirement: The driver's own guest kernel

With `vmOpts.ac.kernel` unset, the driver SHALL boot the guest kernel pinned in
`pkg/driver/ac/kernel.go` from this repository's release, downloaded once and checked against
its pinned digest; `vmOpts.ac.kernel: container` SHALL keep `container`'s default kernel.

#### Scenario: First start

- **WHEN** an instance is created with no `vmOpts.ac.kernel`
- **THEN** `uname -r` in the guest is the pinned kernel release
