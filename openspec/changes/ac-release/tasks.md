## 1. Build and release (lima-driver-ac)

- [x] 1.1 `--version`, version stamped by `make` (R4)
- [x] 1.2 `make dist`: tarballs per arch and `SHA256SUMS` (R1); `make install` installs the templates
- [x] 1.3 `.github/workflows/release.yml` (R3)
- [x] 1.4 README: Homebrew, tarball, `LIMA_DRIVERS_PATH`, `template:ac`

## 2. Homebrew tap (homebrew-tap)

- [ ] 2.1 `soylent-io/homebrew-tap`: `Formula/lima-driver-ac.rb` (R2) and a workflow that installs it on macOS
- [ ] 2.2 The workflow passes: `brew test`, `limactl info` lists `ac`, `template:ac` resolves

## 3. Release and checks

- [x] 3.1 Intel Mac: a `make dist` tarball extracted into a prefix next to MacPorts' `limactl`: `limactl info` lists `ac`; `template:ac` and `template:ac-docker` resolve
- [ ] 3.2 Tag v0.1.0; the release workflow passes; release published
- [ ] 3.3 Intel Mac: the published amd64 tarball's `lima-driver-ac --version` prints `v0.1.0`
