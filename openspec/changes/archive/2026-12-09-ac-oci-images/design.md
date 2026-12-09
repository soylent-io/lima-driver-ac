## Context

- Lima v2.3.1 downloads `images[]` into `<instance>/image` before the driver starts unless
  `image` or `disk` exists, and accepts any `scheme://` location (F-b0-lima-downloads).
- `container create` pulls a missing image [v: `container create … busybox:1.37` pulled it].
- A systemd image boots as an Apple container only with `--cap-add ALL --masked-path NONE
  --read-only-path NONE` and `/sbin/init` (F-b0-systemd-caps).

## Goals / Non-Goals

**Goals:** a template whose `images` name OCI references starts an instance from them.

**Non-Goals:** status, restart and boot-script fixes (B3); mounts (B4); publishing images (B5).

## Decisions

- **I1 — `oci://` scheme in `images[].location`.** Lima's `images` list already carries per-arch
  choices and variants; a scheme keeps that and needs no new Lima field. `oci://` is not a
  scheme Lima downloads, so the placeholder (I2) is required.
- **I2 — placeholder `image` file written in `Create()`.** `Create()` runs before Lima's
  download (`pkg/instance/start.go`); the file holds `oci://<reference>` for humans; the
  driver reads the reference from the template, not the file. `disk` is not used because
  `prepareDisk` would try to read it as a disk image.
- **I3 — create arguments built by one pure function** (`createArgs`), so tests check them
  without running `container`.
- **I4 — `/sbin/init` always.** Every Lima-ready image has it (F-machine-image-reqs,
  F-lima-containers); tarball-based init detection goes with the tarball path.
- **I5 — images are not deleted with the instance.** Several instances may use one image, and
  `container image prune` is the user's call.

## Risks / Trade-offs

- [A user gives a disk-image URL] → validation error that says `vmType: ac` takes `oci://`
  references.
- [Lima later downloads unknown schemes differently] → the placeholder still short-circuits
  it; pinned to v2.3.1 (D-lima-version).
