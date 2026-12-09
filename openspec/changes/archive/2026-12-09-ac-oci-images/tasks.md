## 1. Code (lima-driver-ac)

- [x] 1.1 `ociRef(inst)`: the `oci://` reference for the instance's arch; validation rejects other locations for `ac` (I1)
- [x] 1.2 `Create()` writes the `image` placeholder once (I2)
- [x] 1.3 `createArgs` with `/sbin/init` and the machine flags (I3, I4); first start creates from the reference
- [x] 1.4 Remove `EnsureFs`, `initVM`, `DetectInitSystem`, image removal on delete (I5)
- [x] 1.5 Unit tests: reference per arch, rejected locations, placeholder, create arguments
- [x] 1.6 `images/ubuntu-24.04/Dockerfile`; `templates/ac.yaml` and `docs/ac.md` on `oci://`

## 2. Checks (Intel Mac)

- [x] 2.1 `make test lint`
- [x] 2.2 `limactl start` of `templates/ac.yaml` with the image built locally: no download, container created from the reference, systemd running. Run with B3's status fix: `image` is the 30-byte placeholder, the container's image is `local/lima-ubuntu:24.04`, PID 1 `systemd`, `running` [v: run 2026-12-09]
- [x] 2.3 A template with a tarball URL fails validation with the `oci://` message [v: `limactl create`]; without `os`/`mountType` in the template Lima panics instead (F-b2-validate-panic)
