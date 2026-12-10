## 1. Images and scripts (lima-driver-ac)

- [x] 1.1 Dockerfiles: Ubuntu 26.04, 24.04, Debian 13, Fedora 45 (G4), Alpine 3.24 (G5)
- [x] 1.2 `hack/build-images.sh` (G2) and `make images` over SSH (G1)
- [x] 1.3 `lima-init` waits for OpenRC's default runlevel (G5)
- [x] 1.4 `hack/publish-images.sh` (G3, G6)
- [x] 1.5 Templates per distro; `templates/ac.yaml` on Ubuntu 26.04; `docs/ac.md`

## 2. Checks

- [x] 2.1 `make images` on acola-builder: five archives with `linux/amd64` and `linux/arm64` [v: nested index platforms; F-b5-image-build]
- [x] 2.2 Intel Mac: each image loaded with `container image load` boots to READY with `limactl shell` working; `sudo`, init `running`/`default`, `/` with discard (F-b5-boot-times; fixes F-b5-boot-stages, F-b5-alpine-acpid, F-b5-modules-load, F-b5-fedora, F-b5-pam-systemd, F-b5-discard)
- [x] 2.3 Published to GHCR; `container image pull` of one image on the Mac. Published (F-b5-ghcr); pull waits for the packages to be public [v: 2026-12-10, no registry login: `container image pull` succeeds; anonymous GHCR token reads the manifest of all five tags]
