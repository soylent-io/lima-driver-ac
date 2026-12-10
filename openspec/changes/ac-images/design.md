## Context

- An image needs `/sbin/init`, `sshd`, `sudo`, `sshfs`, and what Lima's boot scripts call:
  `bash` (`lima-init`), `useradd` (no-cloud-init setup), `iptables` and `rsync` (installed at boot
  otherwise, about a minute, F-b0-boot-order), `ip` (host address) (F-lima-containers,
  F-machine-image-reqs).
- The Intel Mac cannot build arm64 images. `acola-builder` has Buildah 1.42, `qemu-user-binfmt`
  (arm64 with the fix-binary flag) and Skopeo (installed 2026-12-10).
- Buildah cannot run inside an acola session: acola's user namespace maps one UID, and image
  layers need the whole subordinate range (`lchown /etc/shadow: invalid argument`).

## Goals / Non-Goals

**Goals:** five images, two arches each, built by one script, booting to READY with the `ac`
driver; published under the repository's GHCR namespace.

**Non-Goals:** Docker or containerd preinstalled (B6 installs them at provision time, as Lima's
templates do); image signing; scheduled rebuilds (B7, CI).

## Decisions

- **G1 — Buildah over SSH on the build host, not through acola.** The build contexts are small
  (one Dockerfile each); `make images` copies `images/` and `hack/` with `rsync` and runs the script
  with `ssh`. Storage under `~/.cache/lima-driver-ac/buildah` on the host.
- **G2 — one multi-arch OCI archive per image.** `buildah manifest push --all` to
  `oci-archive:` keeps both arches in one file; `container image load` takes it on the Mac, and
  publishing pushes the same bytes that were tested.
- **G3 — names.** `ghcr.io/soylent-io/lima-driver-ac/<distro>:<version>`, e.g. `ubuntu:26.04`,
  `alpine:3.24`; local tag `lima-driver-ac/<distro>:<version>`.
- **G4 — systemd images mask the units that fail in a container** (the container-machine list:
  `dev-hugepages.mount`, `sys-fs-fuse-connections.mount`, `systemd-update-utmp`,
  `systemd-tmpfiles-setup`, `console-getty`), empty `machine-id`, `sshd` enabled.
- **G5 — Alpine with OpenRC.** `/sbin/init` is BusyBox init running OpenRC; `inittab` without
  gettys; `sshd` in the default runlevel; `rc_sys` cleared so services are not skipped as in a
  container. `lima-init` waits for the `default` runlevel.
- **G6 — publishing is a separate step** with explicit credentials (`hack/publish-images.sh`), so
  a build never pushes.

## Risks / Trade-offs

- [arm64 builds under emulation are slow] → once per release; the host has 32 cores.
- [Alpine's OpenRC in a namespaced container] → G5; checked by booting it in Lima.
