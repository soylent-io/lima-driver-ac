## Context

- The driver code exists only in two PR branches of Lima forks: #3839's one commit by Anders F
  Björklund and #5279's rework by Nachiket Roy, which carries #3839's code with a
  `Co-authored-by` (F-pr3839, F-pr5279).
- Out of tree it builds against `lima/v2 v2.3.1` after three small API fixes (F-b0-ext-ok), and
  Lima calls `BootScripts()` while building cidata (F-ext-bootscripts).

## Goals / Non-Goals

**Goals:** a repository that builds the driver for both arches, installs it where Lima finds it,
lints, and keeps the authors of the imported code.

**Non-Goals:** behaviour changes (B2 images, B3 lifecycle and boot fixes); templates and images
for users (B5, B6); CI (B7).

## Decisions

- **R1 — authored import commits, not `git filter-repo`.** The two PR branches do not share
  history (#5279 re-created #3839's files), and only a handful of paths matter. Two commits,
  one per PR, with the PR author, the PR head's author date, the files verbatim at the PR's
  paths, and the source commit named in the message, keep who wrote what without importing
  Lima's history. #5279's commit keeps its `Co-authored-by` for Anders F Björklund. Lima's own
  `pkg/driverutil/vm.go` is not imported; only the two functions #5279 added to it
  (`ValidateContainerDriverConfig`, `DetectInitSystem`, with the property list they use).
  This refines D-attribution.
- **R2 — darwin-only package, one module.** The driver needs Apple's `container`; files keep
  their `_darwin.go` names; `make build` sets `GOOS=darwin` for both arches. `go vet` and tests
  run on darwin only.
- **R3 — boot scripts embedded in the driver.** `pkg/driver/ac/boot.Linux/*.sh` is embedded and
  returned by `BootScripts()` as `boot.Linux/<name>`, the WSL2 driver's pattern
  (F-ext-bootscripts); Lima's cidata stays untouched.
- **R4 — lint with golangci-lint v2** and a small config (`govet`, `staticcheck`, `errcheck`,
  `ineffassign`, `unused`, `gofmt`), plus `shellcheck` on the boot scripts.

## Risks / Trade-offs

- [Imported files do not build at their own commit (Lima-internal imports)] → acceptable: the
  import commits record provenance; the next commit makes the tree build.
- [Lima's external-driver API changes in a minor release] → pinned to v2.3.1 (D-lima-version).
