## Why

Every later block assumes Lima can run an instance as an Apple `container` through an
external driver (`openspec/reference/ac-driver/README.md`, D-repo). Nobody has run the existing
`ac` driver against Lima v2.3 or `container` 1.x, and it calls a command that does not exist
(F-ac-image-import). This change is block B0; it answers Q1 (systemd and `boot.sh`), Q2
(cidata mount), Q5 (freezes) and Q9 (stable address), and says how much of PR #5279 survives.

## What Changes

- Build PR #5279's `pkg/driver/ac` (with the `pkg/driverutil` helpers it needs) as an external
  `lima-driver-ac` against `github.com/lima-vm/lima/v2 v2.3.1`, in a throwaway `spike/`
  directory of this repository (repository: lima-driver-ac).
- Work around `image import` by hand (D-oci-images): build a Lima-ready Ubuntu 24.04 OCI image
  from `container machine`'s Dockerfile plus `sudo`, `sshfs`, `openssh-server`, and point the
  driver at it.
- Patch only what blocks a first `limactl start`; record every other defect in `findings.md`
  for B2–B4.
- Start, stop, restart and delete an instance on an Intel Mac (soylent-io/container) and on an
  Apple silicon Mac (Apple's `container`).

No release, no templates beyond the spike's own.

## Capabilities

### New Capabilities

- `ac-driver`: what holds for a Lima instance with `vmType: ac`.

### Modified Capabilities

None.

## Impact

- lima-driver-ac: `spike/` (deleted when B1 lands), `findings.md`, the reference README's
  open questions.
- container, lima, colima: none.
- Needs an Intel Mac with macOS 26 (this one) and an Apple silicon Mac with macOS 26 (Q8).
