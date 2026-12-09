## ADDED Requirements

### Requirement: Instances start from OCI images

For `vmType: ac`, the instance's image SHALL be the `oci://<reference>` in `images[]` for the
instance's arch; the driver SHALL create the container from that reference with `/sbin/init`
as entrypoint and `container machine`'s capability and path flags, without Lima downloading
anything, and SHALL reject any other image location.

#### Scenario: Start from a reference

- **WHEN** `limactl start` runs a template whose `images` hold `oci://local/lima-ubuntu:24.04`
- **THEN** the container `lima-<name>` is created from `local/lima-ubuntu:24.04` and systemd runs as PID 1
- **AND** the instance directory's `image` file is the placeholder, not a downloaded image

#### Scenario: Not an OCI reference

- **WHEN** a template for `vmType: ac` names a rootfs tarball URL
- **THEN** validation fails with an error asking for an `oci://` reference
