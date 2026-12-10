## 1. Code (lima-driver-ac)

- [x] 1.1 `mountArgs` for `virtiofs` mounts and cidata (M1); comma validation (M2); unit tests
- [x] 1.2 Create missing host directories (M4); cidata mounted, `tar` copy removed
- [x] 1.3 `ac-mounts.json` written at create; warning at start when the mounts changed (M3); unit test
- [x] 1.4 `templates/ac.yaml` mounts `~` and `/tmp/lima`; `docs/ac.md`

## 2. Checks (Intel Mac)

- [x] 2.1 `make test lint` (build and golangci-lint through acola on acola-builder; tests and shellcheck on the Mac)
- [x] 2.2 virtiofs: `~` readable and not writable in the guest; `/tmp/lima` writable both ways; cidata `ro`. READY 13.7 s [v: run 2026-12-10]
- [x] 2.3 Restart keeps the mounts; a changed `mounts` in `lima.yaml` logs the warning. The warning is raised in `Validate()`: the driver's logs from `Start` go only to `driver.stderr.log` [v: run]
- [x] 2.4 `mountType: reverse-sshfs`: `~` mounted by Lima over SSH (`fuse.sshfs`, ro), `/tmp/lima` rw; only cidata passed to container [v: run]
