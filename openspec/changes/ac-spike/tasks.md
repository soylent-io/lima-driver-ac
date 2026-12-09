## 1. Build

- [ ] 1.1 Record the hosts: model, macOS build, `container --version` (soylent-io/container on Intel, Apple's on Apple silicon), `limactl --version` (v2.3.1), Go version
- [ ] 1.2 `spike/`: Go module requiring `github.com/lima-vm/lima/v2 v2.3.1`; copy PR #5279's `pkg/driver/ac` and the `pkg/driverutil` functions it calls; `cmd/lima-driver-ac/main.go` with `server.Serve` (S1)
- [ ] 1.3 `go build` for `darwin/amd64` and `darwin/arm64`; record what had to change to build out of tree
- [ ] 1.4 Ship the no-cloud-init boot scripts through `BootScripts()` instead of Lima's cidata (F-ext-bootscripts)
- [ ] 1.5 Build the Lima-ready Ubuntu 24.04 image with `container build` (S2); the driver creates from it instead of `image import`

## 2. Run (Intel Mac, soylent-io/container)

- [ ] 2.1 `LIMA_DRIVERS_PATH=… limactl start --vm-type=ac`: record where it stops; patch only blockers
- [ ] 2.2 With and without `container machine`'s flags and `/sbin/init`: does systemd come up and does `boot.sh` finish (Q1, S3)
- [ ] 2.3 cidata mounted read-only instead of copied (Q2, S4)
- [ ] 2.4 `limactl shell`: user, home, `sudo`, network, DNS; Lima's home mount present or not (F-ac-mounts)
- [ ] 2.5 `limactl stop`, `limactl start`, `limactl delete`: status while stopped (F-ac-list-all), IP before and after restart (Q9)
- [ ] 2.6 Keep an instance under CPU and disk load for 4 hours; record freezes and the `container` version (Q5)

## 3. Run (Apple silicon Mac, Apple's container)

- [ ] 3.1 Repeat 2.1–2.5 with the `darwin/arm64` build and an arm64 image
- [ ] 3.2 Repeat 2.6

## 4. Record

- [ ] 4.1 `findings.md`: what ran, what failed and why, the defects for B2–B4, the patches made in `spike/`
- [ ] 4.2 Reference README: answer Q1, Q2, Q5, Q9; link this change's archive in B0's row once merged
- [ ] 4.3 If an instance cannot boot `boot.sh` as an Apple container: revisit D-create-not-machine (try `container machine`) before starting B1
