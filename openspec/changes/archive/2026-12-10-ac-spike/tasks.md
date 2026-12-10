## 1. Build

- [x] 1.1 Record the hosts: model, macOS build, `container --version` (soylent-io/container on Intel, Apple's on Apple silicon), `limactl --version` (v2.3.1), Go version. Intel: MacBookPro16,2, macOS 26.7.3 (25G342), soylent-io/container 1.7.1-multiarch.1 (`21ae158`), Lima 2.3.1 (MacPorts), Go 1.27.3
- [x] 1.2 `spike/`: Go module requiring `github.com/lima-vm/lima/v2 v2.3.1`; copy PR #5279's `pkg/driver/ac` and the `pkg/driverutil` functions it calls; `cmd/lima-driver-ac/main.go` with `server.Serve` (S1)
- [x] 1.3 `go build` for `darwin/amd64` and `darwin/arm64`; record what had to change to build out of tree (F-b0-ext-ok)
- [x] 1.4 Ship the no-cloud-init boot scripts through `BootScripts()` instead of Lima's cidata (F-ext-bootscripts)
- [x] 1.5 Build the Lima-ready Ubuntu 24.04 image with `container build` (S2); the driver creates from it instead of `image import`: `oci://` locations and an `image` placeholder (F-b0-lima-downloads)

## 2. Run (Intel Mac, soylent-io/container)

- [x] 2.1 `LIMA_DRIVERS_PATH=… limactl start --vm-type=ac`: record where it stops; patch only blockers. READY after F-b0-ga-sock, F-b0-orphan; port forwarding needs F-b0-inet-diag's kernel
- [x] 2.2 With and without `container machine`'s flags and `/sbin/init`: does systemd come up and does `boot.sh` finish (Q1, S3). Flags required (F-b0-systemd-caps); `boot.sh` finishes after the fixes in F-b0-boot-order, F-b0-ntp
- [x] 2.3 cidata mounted read-only instead of copied (Q2, S4): works (F-b0-cidata-mount)
- [x] 2.4 `limactl shell`: user, home, `sudo`, network, DNS; Lima's home mount present or not (F-ac-mounts). F-b0-shell, F-b0-host-address
- [x] 2.5 `limactl stop`, `limactl start`, `limactl delete`: status while stopped (F-ac-list-all), IP before and after restart (Q9). F-b0-cycle
- [x] 2.6 Keep an instance under CPU and disk load for 4 hours; record freezes and the `container` version (Q5). Ran 51 minutes, 0 failures, stopped for the Mac's full disk (F-b0-load, F-b5-discard); the 4-hour run moves to B7 with discard on

## 3. Run (Apple silicon Mac, Apple's container)

- [ ] 3.1 Repeat 2.1–2.5 with the `darwin/arm64` build and an arm64 image — moved to B7 (no Apple silicon Mac, Q8)
- [ ] 3.2 Repeat 2.6 — moved to B7 (Q8)

## 4. Record

- [x] 4.1 `findings.md`: what ran, what failed and why, the defects for B2–B4, the patches made in `spike/` (F-b0-*; spike code in commit `ab1008d`)
- [x] 4.2 Reference README: answer Q1, Q2, Q5, Q9; link this change's archive in B0's row once merged
- [x] 4.3 If an instance cannot boot `boot.sh` as an Apple container: revisit D-create-not-machine (try `container machine`) before starting B1. Not needed: it boots
