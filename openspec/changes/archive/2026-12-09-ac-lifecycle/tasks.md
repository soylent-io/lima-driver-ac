## 1. Code (lima-driver-ac)

- [x] 1.1 `parseContainers` for container 1.7's `list --all --format=json`; status and address from it (L1); fixture test
- [x] 1.2 `SSHAddress` returns the container's address; `GuestAgentConn` returns `"unix"`
- [x] 1.3 Orphans: `InspectStatus` reports `Stopped` without a host agent; `Start` restarts a running container (L2); unit test for the mapping
- [x] 1.4 Boot scripts: order (L3), logind kept, NTP replacement (L4), host address, `lima-init` waits for systemd (L6)
- [x] 1.5 `vmOpts.ac.kernel` → `--kernel` (L5); `VMOpts`, `CPUs`, `Memory`, `User` known properties (no false "Ignoring"); tests for options and create arguments
- [x] 1.6 `docs/ac.md`, `templates/ac.yaml`

## 2. Checks (Intel Mac)

- [x] 2.1 `make test lint`
- [x] 2.2 `limactl start` of `templates/ac.yaml` with `vmOpts.ac.kernel`: READY, not degraded, 16.9 s fresh; guest 8093 on the Mac's `127.0.0.1` within 3 s [v: run 2026-12-09]
- [x] 2.3 `stop`, `start`, `delete`: `Stopped` while stopped, no re-create on start, address re-read, container removed and image kept. Restart 7.7 s, address .28 → .29 [v: run]
- [x] 2.4 Orphan: kill the host agent; `limactl list` shows `Stopped`; `limactl start` reaches READY in 9.8 s [v: `kill -9` of the host agent]
- [x] 2.5 `host.lima.internal` reaches the Mac from the guest: 192.168.64.1, the Mac's sshd answers [v: run]
