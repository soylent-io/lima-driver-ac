## Why

`templates/ac.yaml` points at `local/lima-ubuntu:24.04`, an image each user has to build
first, for one distro (F-lima-containers, F-machine-image-reqs). Block B5 of
`openspec/reference/ac-driver/README.md`: Lima-ready OCI images for the common distros, for
`linux/amd64` and `linux/arm64`, built reproducibly and published.

## What Changes

- `images/<distro>/Dockerfile` for Ubuntu 26.04 and 24.04, Debian 13, Fedora 45 (systemd) and
  Alpine 3.24 (OpenRC): `/sbin/init`, `bash`, `sudo`, `sshd`, `sshfs`, `iptables`, `rsync`,
  `iproute2`, `useradd` (repository: lima-driver-ac).
- `hack/build-images.sh`: Buildah builds of each image for both arches into one multi-arch
  OCI archive per image (`dist/images/<name>.tar`); `make images` runs it on the build host
  (`IMAGE_HOST`, default `acola-builder`) over SSH and copies the archives back.
- `hack/publish-images.sh`: pushes the archives to
  `ghcr.io/soylent-io/lima-driver-ac/<distro>:<version>`.
- `lima-init` waits for OpenRC's default runlevel as it waits for systemd.
- `templates/ac.yaml` on the published Ubuntu 26.04 image; one template per distro.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ac-driver`: published Lima-ready images.

## Impact

- lima-driver-ac: `images/`, `hack/`, `Makefile`, `templates/`, `pkg/driver/ac/lima-init.TEMPLATE`, `docs/ac.md`.
- acola-builder: Buildah storage under `~/.cache/lima-driver-ac`.
- GHCR: packages under `soylent-io/lima-driver-ac`.
