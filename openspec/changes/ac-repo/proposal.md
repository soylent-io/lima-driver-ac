## Why

B0 ran the `ac` driver from a throwaway `spike/` module (F-b0-ext-ok). Block B1 of
`openspec/reference/ac-driver/README.md` turns it into the repository's real layout, with the
code imported under its authors (D-attribution) and the boot scripts the driver needs shipped
through `BootScripts()` (F-ext-bootscripts), so B2 and B3 change one tree.

## What Changes

- Import the driver from lima-vm/lima#3839 (Anders F Björklund) and #5279 (Nachiket Roy) as
  two commits with their authors and dates, files verbatim (repository: lima-driver-ac).
- Go module `github.com/soylent-io/lima-driver-ac` on `github.com/lima-vm/lima/v2 v2.3.1`
  (D-lima-version); `cmd/lima-driver-ac`, `pkg/driver/ac`; the two helpers from #5279's
  `pkg/driverutil/vm.go` moved into `pkg/driver/ac`.
- Build fixes for Lima v2.3.1 found in B0: no `pkg/ptr`, `ListSnapshots` returning
  `[]driver.Snapshot`, no `limatype.AC` (F-b0-ext-ok).
- Boot scripts from #5279's cidata change embedded and returned by `BootScripts()`.
- `Makefile`: `build` for `darwin/amd64` and `darwin/arm64`, `install` into
  `$(PREFIX)/libexec/lima`, `test`, `lint` (golangci-lint), `clean`.
- `spike/` removed; behaviour fixes from B0 land in B2 and B3, not here.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ac-driver`: the driver is built from this repository and found by Lima.

## Impact

- lima-driver-ac: new `go.mod`, `cmd/`, `pkg/`, `templates/`, `docs/`, `Makefile`,
  `.golangci.yml`; `spike/` deleted.
- container, lima, colima: none.
