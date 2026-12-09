## Why

The imported driver starts an instance by importing a rootfs tarball with
`container image import`, which exists neither in Apple's `container` nor in the fork
(F-ac-image-import), so no instance gets past its first start. Block B2 of
`openspec/reference/ac-driver/README.md` makes instances start from OCI images
(D-oci-images). B0 showed such a container boots only with `container machine`'s flags and
`/sbin/init` (F-b0-systemd-caps), so those come with it (moved here from B3).

## What Changes

- `images[].location: oci://<reference>` per arch selects the image; any other location is
  rejected for `vmType: ac` with an error naming `oci://` (repository: lima-driver-ac).
- `Create()` writes Lima's `image` file as a placeholder holding the reference, so Lima
  skips its own download (F-b0-lima-downloads).
- First start: `container create --name lima-<instance> --cpus --memory --entrypoint /sbin/init
  --cap-add ALL --masked-path NONE --read-only-path NONE <reference>`; `container` pulls the
  image if it is missing [v: B2 check of `container create`].
- Removed: rootfs download (`EnsureFs`), `image import`, init detection from a tarball; delete
  no longer removes images (the image store is shared).
- `images/ubuntu-24.04/Dockerfile`: the Lima-ready image used by the template until B5
  publishes images; `templates/ac.yaml` names it for both arches.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ac-driver`: instances start from OCI images.

## Impact

- lima-driver-ac: `pkg/driver/ac`, `templates/ac.yaml`, `images/`, `docs/ac.md`.
- container, lima, colima: none.
