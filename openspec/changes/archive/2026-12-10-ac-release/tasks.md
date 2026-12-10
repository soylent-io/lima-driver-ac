## 1. Build and release (lima-driver-ac)

- [x] 1.1 `--version`, version stamped by `make` (R4)
- [x] 1.2 `make dist`: tarballs per arch and `SHA256SUMS` (R1); `make install` installs the templates
- [x] 1.3 `.github/workflows/release.yml` (R3)
- [x] 1.4 README: Homebrew, tarball, `LIMA_DRIVERS_PATH`, `template:ac`
- [x] 1.5 Defaults filled in `Configure` (F-b8-configure); `mountType` optional in templates
- [x] 1.6 `.github/workflows/ci.yml`: test, build and lint on an Intel and an Apple silicon runner (the first v0.1.0 run failed on an arm64-only test bug)
- [x] 1.7 Intel Mac: `limactl create` and `start` from a template without `mountType`: READY, virtiofs mounts [v: 2026-12-10]
- [x] 1.8 Lima's NTP script replaced by overwriting it in cidata at start, not through `BootScripts` (F-b8-ntp-override); mounts' `Location`, `MountPoint`, `Writable` no longer reported as ignored
- [x] 1.9 Release v0.1.1 with 1.8; tap formula updated [v: tap run on both arches, amd64 `--version` v0.1.1]

## 2. Homebrew tap (homebrew-tap)

- [x] 2.1 `soylent-io/homebrew-tap`: `Formula/lima-driver-ac.rb` (R2) and a workflow that installs it on macOS
- [x] 2.2 The workflow passes: `brew test`, `limactl info` lists `ac`, `template:ac` resolves [v: tap run 48525376950, macos-latest and macos-15-intel]

## 3. Release and checks

- [x] 3.1 Intel Mac: a `make dist` tarball extracted into a prefix next to MacPorts' `limactl`: `limactl info` lists `ac`; `template:ac` and `template:ac-docker` resolve
- [x] 3.2 Tag v0.1.0; the release workflow passes; release published
- [x] 3.3 Intel Mac: the published amd64 tarball's `lima-driver-ac --version` prints `v0.1.0`
