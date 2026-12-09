## Context

From `openspec/reference/ac-driver/findings.md`:

- The `ac` driver drives the `container` CLI and starts an instance by importing a rootfs
  tarball, creating a container with the image's init as entrypoint, copying cidata in and
  running Lima's `boot.sh` over `container exec` (F-ac-cli, F-ac-flow).
- `image import` is missing (F-ac-image-import); stopped instances look uninitialized
  (F-ac-list-all); mounts, disk size and capabilities are not passed (F-ac-mounts, F-ac-caps).
- An external driver needs no Lima change for its vmType or boot scripts (F-ext-vmtype,
  F-ext-bootscripts), but this has not been run.

## Goals / Non-Goals

**Goals:** one Ubuntu instance started, used over `limactl shell`, stopped, started again and
deleted, on each host; answers to Q1, Q2, Q5, Q9; a list of defects for B2–B4.

**Non-Goals:** repository layout, history import and lint (B1); image publishing (B5);
mounts beyond a check that Lima's home mount is absent or present (B4); Docker (B6).

## Decisions

- **S1 — spike out of tree, in `spike/`.** Building outside Lima's tree is the thing to check
  (F-ext-vmtype, F-ext-bootscripts); `spike/` keeps the throwaway code apart from B1's import
  with history (D-attribution), and is deleted by B1.
- **S2 — local OCI image instead of `image import`.** `container build` of the Ubuntu machine
  Dockerfile (F-machine-image-reqs) with Lima's extra packages (F-lima-containers); the driver
  `create`s from the image tag. This tests D-oci-images early.
- **S3 — create flags as `container machine`.** Q1 is only meaningful with
  `--cap-add ALL --masked-path NONE --read-only-path NONE` and `/sbin/init` (D-create-not-machine);
  the spike tries once without them to record whether they are needed.
- **S4 — cidata both ways.** Mount it with `-v <instance>/cidata:/mnt/lima-cidata:ro`; fall back
  to the existing copy if `boot.sh` fails, and record why (Q2).

## Risks / Trade-offs

- [`container` freezes under load (F-colima)] → B0 keeps an instance busy for hours (Q5); if it
  reproduces, report upstream with the version before going on.
- [Lima rejects an unknown vmType somewhere `limactl` validates] → record where; the fix is an
  upstream Lima PR, not a fork (README rules).
- [No Apple silicon Mac (Q8)] → Intel results are recorded; Apple silicon tasks stay open.
