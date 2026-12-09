## Context

From `openspec/reference/ac-driver/findings.md`: container 1.7's JSON (F-b0-json-schema),
`list` hiding stopped containers (F-b0-list-all), the address changing on each start
(F-b0-ip-changes), the SSH loopback (F-b0-ssh-loopback), the guest-agent proxy clash
(F-b0-ga-sock), orphans (F-b0-orphan), boot scripts (F-b0-boot-order, F-b0-ntp), the host
address (F-b0-host-address), the kernel without `INET_DIAG` (F-b0-inet-diag), and the root disk
(Q7: a fixed sparse ext4, `/dev/vdb` 504 GiB; container has no rootfs size option, only volumes).

## Goals / Non-Goals

**Goals:** `limactl start`, `shell`, `stop`, `start`, `delete` and automatic port forwarding work
on the Intel Mac, from `templates/ac.yaml`; behaviour covered by unit tests.

**Non-Goals:** host mounts and mounted cidata (B4); published images and a default kernel
(B5, containerization); Apple silicon runs (B7).

## Decisions

- **L1 — one parser for `container list --all --format=json`.** `parseContainers` decodes the
  1.7 shape; status and address come from it; a fixture from a real run is the test.
  `container inspect` is not used: it errors for a missing container, while a list does not.
- **L2 — orphan = running container, no host agent.** `InspectStatus` maps it to `Stopped`
  (Lima reads `HostAgentPID` before asking the driver), so `limactl start` proceeds, and
  `Start` stops and starts it to give `boot.sh` and the forwards a clean boot.
- **L3 — boot-script order by name.** The no-cloud-init setup becomes
  `00-00-no-cloud-init-setup.sh` so it creates the user before Lima's
  `00-systemd-user-group.sh`; the host-address fix is `06-zz-ac-host-address.sh`, after Lima's
  `06-etc-hosts.sh`.
- **L4 — Lima's NTP wait replaced by a same-name script.** Lima writes driver scripts after its
  own, so `00-check-rtc-and-wait-ntp.sh` from the driver wins; it starts with `exit 0`, which
  stays correct even though Lima overwrites the file without truncating it (F-b0-ntp).
  Reported upstream as a request for a driver opt-out (B9).
- **L5 — kernel through `vmOpts.ac.kernel`**, Lima's place for driver options; the value is
  typed by a JSON round-trip rather than `limayaml.Convert`, which would pull yq and Lima's
  block-device code into the driver; `~` is expanded; a missing file fails
  validation. Without it the instance works but ports are not forwarded; the driver logs that
  once at start.
- **L6 — `lima-init` waits for systemd** (`systemctl is-system-running --wait`, 60 s) so dbus
  and sshd are up before Lima's scripts.

## Risks / Trade-offs

- [container changes its JSON again] → one parser and a fixture per version.
- [Lima changes the order it writes cidata] → L4 would silently stop overriding; the B7 template
  test catches a 60 s NTP wait.
