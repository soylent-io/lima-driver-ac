## Why

An `ac` instance gets no host folders: the driver passes none to `container create`
(F-ac-mounts), and Lima's own virtiofs mounting runs only for `vz`, through cloud-init's fstab
(`05-lima-mounts.sh` exits for any other vmType), which `ac` does not use. Its cidata is still
copied in with `tar` although a read-only mount works (F-b0-cidata-mount). Block B4 of
`openspec/reference/ac-driver/README.md`; answers Q3.

## What Changes

All in lima-driver-ac:

- For `mountType: virtiofs`, each `mounts[]` entry becomes
  `container create --mount type=virtiofs,source=<location>,target=<mountPoint>[,readonly]`;
  `writable: false` (Lima's default) is read-only. `reverse-sshfs` stays Lima's (host agent over
  SSH), nothing passed to `container`.
- Missing host directories are created before the container; a location or mount point with a
  comma is rejected (`--mount` is comma-separated).
- Mounts are fixed when the container is created: the driver records them in the instance
  directory and warns at start when `lima.yaml` no longer matches.
- cidata is mounted read-only at `/mnt/lima-cidata` instead of copied.
- `templates/ac.yaml` mounts `~` (read-only) and `/tmp/lima` (writable), as Lima's default
  template does.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ac-driver`: host folders and cidata.

## Impact

- lima-driver-ac: `pkg/driver/ac`, `templates/ac.yaml`, `docs/ac.md`.
