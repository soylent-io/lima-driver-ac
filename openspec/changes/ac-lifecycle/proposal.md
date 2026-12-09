## Why

With B2 an instance is created from an OCI image, but the imported driver cannot read
`container` 1.7's status, loses stopped instances, points SSH at the Mac, clashes with Lima
over the guest-agent socket, leaves orphaned containers, fails its own boot scripts, and
forwards no ports on container's default kernel (F-b0-json-schema, F-ac-list-all,
F-b0-ssh-loopback, F-b0-ga-sock, F-b0-orphan, F-b0-boot-order, F-b0-ntp, F-b0-inet-diag).
Block B3 of `openspec/reference/ac-driver/README.md` fixes the lifecycle, carrying B0's spike
fixes over with tests.

## What Changes

All in lima-driver-ac:

- Status from `container list --all --format=json` in 1.7's shape (`status.state`,
  `status.networks[].ipv4Address`); the SSH address is the container's, re-read after each
  start (Q9).
- `GuestAgentConn` returns `"unix"`, so Lima's external-driver server binds no proxy over the
  SSH forward.
- A container running without a host agent is reported `Stopped`, and `Start` restarts it.
- Boot scripts: the no-cloud-init user setup runs first; logind stays enabled; Lima's NTP wait
  is replaced (vminitd sets the clock); `host.lima.internal` is the vmnet gateway;
  `lima-init` waits for systemd before `boot.sh`.
- `vmOpts.ac.kernel`: a guest kernel passed as `container create --kernel`, for a kernel with
  `CONFIG_INET_DIAG` so Lima forwards guest ports.
- Docs: kernel option, fixed root disk (`disk:` ignored, Q7), host address.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ac-driver`: start, stop, restart, delete and port forwarding of an `ac` instance.

## Impact

- lima-driver-ac: `pkg/driver/ac`, `templates/ac.yaml`, `docs/ac.md`.
- containerization: none here; a default kernel with `CONFIG_INET_DIAG` for `container` is a
  later proposal to the fork (F-b0-inet-diag).
- lima: upstream reports for F-b0-ga-sock, F-b0-inet-diag, F-b0-ntp's overwrite, F-b2-validate-panic (B9).
