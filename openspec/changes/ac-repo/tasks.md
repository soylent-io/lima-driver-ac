## 1. Import (lima-driver-ac)

- [ ] 1.1 Commit #3839's files from afbjorklund/lima@7d64634 verbatim, author Anders F Björklund, date 2025-08-08 (R1)
- [ ] 1.2 Commit #5279's files from Nachiket-Roy/lima@a1a9942 verbatim, author Nachiket Roy, date 2026-07-19, `Co-authored-by` Anders F Björklund; the two `driverutil` functions only (R1)

## 2. Layout and build (lima-driver-ac)

- [ ] 2.1 `go.mod` on `lima/v2 v2.3.1`; `cmd/lima-driver-ac`, `pkg/driver/ac`; helpers moved into the package
- [ ] 2.2 Lima v2.3.1 API fixes (F-b0-ext-ok)
- [ ] 2.3 Boot scripts embedded and returned by `BootScripts()` (R3); unit test for the returned names
- [ ] 2.4 `Makefile` (`build`, `install`, `test`, `lint`, `clean`) and `.golangci.yml` (R2, R4)
- [ ] 2.5 Remove `spike/`; README: build and install

## 3. Checks (Intel Mac)

- [ ] 3.1 `make build`: Mach-O binaries for x86_64 and arm64
- [ ] 3.2 `make test` and `make lint` pass
- [ ] 3.3 `make install PREFIX=<dir>`; `LIMA_DRIVERS_PATH=<dir>/libexec/lima limactl info` lists `ac`
