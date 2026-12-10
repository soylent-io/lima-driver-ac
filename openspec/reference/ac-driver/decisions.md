# Decisions — Apple Container driver for Lima

Choices that span blocks. A choice about one block lives in that change's `design.md`.
A superseded entry is marked in place, not removed.

## D-repo — an external driver in its own repository, not a Lima fork

2026-12-09. Lima loads `lima-driver-<name>` executables (F-ext-discovery), an external driver
can name its own vmType and ship its own boot scripts (F-ext-vmtype, F-ext-bootscripts), and
upstream has not merged or decided on an in-tree driver (F-pr3839, F-pr5279). So the driver
lives in `soylent-io/lima-driver-ac`, built against released Lima, laid out like
afbjorklund/lima-driver-proxmox. If Lima later takes it in tree, this repository becomes the
source of that PR (B9).

## D-name — `ac`

2026-12-09. vmType `ac`, binary `lima-driver-ac`, package `pkg/driver/ac`: the name the
existing code, templates and docs use (F-pr5279). Renamed if upstream settles on another
name (Q6).

## D-lima-version — build against Lima v2.3.1, follow its releases

2026-12-09. The external driver API is experimental (F-ext-discovery); pin the latest release
(F-lima-version) and move with each release, not with `master`.

## D-cli — drive the `container` CLI

2026-12-09. The driver is Go; `container`'s own API is XPC with Swift clients. The CLI with
`--format=json` output is the stable surface and what both existing drivers use (F-ac-cli,
F-colima). Each call is wrapped in one function so a later switch is local.

## D-create-not-machine — `container create` with machine-equivalent flags

2026-12-09. `container machine` would give init as PID 1 and persistence (F-machine), but it
also provisions the user, home mount and sudo itself, which Lima's boot scripts own. The
driver uses `container create` with `--cap-add ALL --masked-path NONE --read-only-path NONE`
and `/sbin/init` (F-ac-caps, F-ac-entrypoint), so Lima stays the only provisioner, as with
WSL2. Revisit if `container machine` can turn its provisioning off.

## D-oci-images — instances start from OCI images

2026-12-09. `container image import` does not exist (F-ac-image-import). Instances start from
OCI images that `container` pulls (or `image load`s from an OCI archive for local images);
templates name an OCI reference per arch. This removes the dependency on
apple/container#1772 and uses the same images a `container machine` could
(F-machine-image-reqs, F-lima-containers).

## D-both-arch — Apple silicon and Intel

2026-12-09. `darwin/arm64` with Apple's `container`; `darwin/amd64` with soylent-io/container
(F-fork-intel), guests of the host's architecture only. Images and templates carry both
arches. The development Mac is Intel; Apple silicon checks need another Mac (Q8).

Refined 2026-12-10: no Apple silicon Mac is available, so every Apple silicon run is
skipped; the arm64 binaries and images are built and published but untested.

## D-attribution — keep the authors of the starting code

2026-12-09. The driver starts from PR #5279's `pkg/driver/ac` and helpers, which carry
PR #3839's code (F-pr3839, F-pr5279), and authorship was already disputed there. B1 imports
the files with their git history (`git filter-repo` on the PR branches, paths kept or
renamed) rather than copying them; where history cannot be kept, the commit carries
`Co-authored-by` for afbjorklund and Nachiket-Roy. Files keep
`SPDX-FileCopyrightText: Copyright The Lima Authors` and Apache-2.0 (`LICENSE`).

Refined in B1 (`ac-repo` design R1): the PR branches share no history, so the import is two
authored commits, one per PR (author, author date, source commit named), files verbatim;
Lima's own `pkg/driverutil/vm.go` is not imported, only the two functions #5279 added.
