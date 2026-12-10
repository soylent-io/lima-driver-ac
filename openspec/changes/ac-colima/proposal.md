## Why

Block B10 of `openspec/reference/ac-driver/README.md`: Colima (abiosoft/colima#1335) is how
most people run Docker on Lima; with `--vm-type ac` each Colima VM is an Apple container.

## What Changes

- Colima (soylent-io/colima, branch `vm-type-ac`; upstream PR to abiosoft/colima): vmType `ac`
  on macOS 26, validated (`container` on `PATH`, `ac` in `limactl info`, runtime docker or
  none, host arch, no 9p, no network address or bridged mode, no Kubernetes); Lima YAML without
  user-v2 networks, disk size or CPU type; virtiofs by default; OCI image per runtime; no runtime
  data disk, disk resize or binfmt; docs.
- lima-driver-ac: image `ubuntu:26.04-docker` (Docker Engine preinstalled, as Colima's images
  have it); docs.

## Impact

- Colima: `cmd/start.go`, `config`, `environment/vm/lima`, `util`, docs.
- lima-driver-ac: `images/ubuntu-26.04-docker`, `docs/ac.md`.
