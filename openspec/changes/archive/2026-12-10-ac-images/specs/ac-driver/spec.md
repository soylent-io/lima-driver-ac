## ADDED Requirements

### Requirement: Lima-ready images for ac

The repository SHALL build Lima-ready OCI images for Ubuntu 26.04 and 24.04, Debian 13,
Fedora 45 and Alpine 3.24, each for `linux/amd64` and `linux/arm64`, and each SHALL boot to
READY as an `ac` instance with the host user's shell, `sudo` and SSH.

#### Scenario: Boot each image

- **WHEN** an `ac` instance is started from one of the images on a host of either arch
- **THEN** it reaches READY and `limactl shell <name> -- sudo true` succeeds
