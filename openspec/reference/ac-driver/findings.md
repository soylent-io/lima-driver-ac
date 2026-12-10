# Findings — the state before the blocks

Read on 2026-12-09: lima `master` `dfc23cd` (release v2.3.1), lima PR #5279 head `a1a9942`
(Nachiket-Roy/lima `feature/unify-container-drivers`), lima PR #3839 head `7d64634`
(afbjorklund/lima `ac`), soylent-io/container `21ae158a`, its Containerization checkout
`23de913`. Marks as in `README.md`. In this file, `vm_darwin.go` and `ac_driver_darwin.go`
are the PR #5279 copies under `pkg/driver/ac/`.

## Upstream

- **F-no-driver** — No Lima Apple Container driver is released. Tracking issue
  [lima#3788](https://github.com/lima-vm/lima/issues/3788) is open (last activity 2026-06).
  Lima's maintainer quoted developers "trying Apple Containers" with the 2.0 driver API
  [v: `gh issue view`; CNCF Lima v2.0 post].
- **F-pr3839** — [lima#3839](https://github.com/lima-vm/lima/pull/3839) "Apple Container external
  driver for macOS", afbjorklund, one commit, +775. Closed (closedAt 2026-07-04; on 2026-01-31
  he wrote "I will close this for now, and reopen it later"); on 2026-06-04 he said focus had moved to Windows/Hyper-V and he might
  reopen it for Lima 3.0 [v: `gh pr view`, comments].
- **F-pr5279** — [lima#5279](https://github.com/lima-vm/lima/pull/5279) "unify container-based
  drivers for WSL2, AC, and DC", Nachiket-Roy, draft, +1632 −144, 8 commits, last update
  2026-07-21. Carries #3839's `ac` driver, a Docker-container (`dc`) driver, shared helpers in
  `pkg/driverutil/vm.go` (`ValidateContainerDriverConfig`, `DetectInitSystem`) and adds
  `02-no-cloud-init-setup.sh`, `00-disable-networkd-wait-online.sh` to Lima's cidata. Review:
  AkihiroSuda asked "Could this be experimented in a third-party repository?"; afbjorklund
  objected to lost authorship (Co-authored-by was then added), asked for it to be split into
  patches, and said making the drivers external "isn't decided yet"; names may change
  ("apple", "kata") [v: `gh pr view`, `gh pr diff --name-only`, comments].
- **F-colima** — [colima#1335](https://github.com/abiosoft/colima/issues/1335) is open. On
  2026-06-24 abiosoft wrote he will implement Apple container support now that 1.0 and
  container machines exist, but sees "random freezes periodically (even with the latest stable
  v1.0)" and wants `brew install`/`upgrade container` to work without extra steps.
  [colima#1344](https://github.com/abiosoft/colima/pull/1344) (runtime calling the `container`
  CLI, +352) is open, conflicting, stalled since 2025-07 [v: `gh issue view`, `gh pr view`].
- **F-image-import-pr** — [apple/container#1772](https://github.com/apple/container/pull/1772) "Add
  `container image import` to create an image from a rootfs tarball" is open since 2026-06-20
  [v: `gh search`].
- **F-design-one-vm** — A Lima instance is one VM; Docker inside it shares that VM's kernel, as
  with Lima's `vz` driver. One VM per Docker container is a different design (a containerd
  shim on Containerization, or socktainer for the Docker API) [i].

## Lima external drivers

- **F-lima-version** — Latest Lima is v2.3.1 (2026-12-07). afbjorklund's out-of-tree
  `lima-driver-proxmox` builds against `github.com/lima-vm/lima/v2 v2.2.0` [v: `gh release
  list`, its `go.mod`].
- **F-ext-discovery** — An external driver is an executable `lima-driver-<name>` found in
  `LIMA_DRIVERS_PATH` or `<prefix>/libexec/lima/`; `main` calls
  `server.Serve(ctx, driver)`; the gRPC contract is `pkg/driver/external/driver.proto`. The
  docs mark the external driver API experimental [v: lima `website/.../dev/drivers.md`,
  `pkg/registry/registry.go`, proxmox `cmd/lima-driver-proxmox/main.go`].
- **F-ext-vmtype** — `VMType` is a `string` alias; the built-in list is `qemu`, `vz`, `wsl2`,
  `hcs`. The proxmox driver sets `vmType: "proxmox"` in `FillConfig` without any Lima change
  [v: lima `pkg/limatype/lima_yaml.go:78,101-111`; proxmox `proxmox_driver.go:69-72`]. So an
  external `ac` driver needs no Lima change for its vmType [i: not yet run].
- **F-ext-bootscripts** — A driver can add boot scripts through `BootScripts()`: the WSL2 driver
  returns its embedded `boot.Linux/` directory [v: lima
  `pkg/driver/wsl2/wsl_driver_windows.go:202-214`]. Lima `master` has no
  `02-no-cloud-init-setup.sh` in `pkg/cidata/cidata.TEMPLATE.d/boot.Linux/`; PR #5279 adds it
  there, PR #3839 had it under `pkg/driver/ac/boot.Linux/` [v: `gh api` directory listings].
- **F-features** — `DriverFeatures`: `CanRunGUI`, `DynamicSSHAddress`, `StaticSSHPort`,
  `SkipSocketForwarding`, `NoCloudInit`, `RosettaEnabled`, `RosettaBinFmt`,
  `SupportedImageFormats` [v: lima `pkg/driver/driver.go`].

## The existing `ac` driver (PR #5279)

- **F-ac-cli** — It drives the `container` CLI with `exec.Command`: `image import`, `create`,
  `start`, `exec`, `stop`, `rm -f`, `image rm`, `list --format=json` [v: `vm_darwin.go`].
- **F-ac-flow** — First `Start`: download `images[].location` (a rootfs tarball) to the base
  disk, `container image import` it as `lima-<name>`, `container create --name lima-<name>
  --cpus --memory --entrypoint <init>`, `container start`, copy cidata in, run `boot.sh`
  through `container exec -i … /bin/bash` in a goroutine; stop the container when the
  host agent's context ends [v: `ac_driver_darwin.go` `Start`, `vm_darwin.go:25-176`].
- **F-ac-image-import** — `container image import` exists neither in apple/container `main`
  (`Sources/ContainerCommands/Image/`: delete, inspect, list, load, prune, pull, push, save,
  tag) nor in soylent-io/container (image commands: load, save, export, commit, …), so the
  first start fails [v: `gh api` directory listing; `grep commandName` in
  `Sources/ContainerCommands`]. It needs apple/container#1772 (F-image-import-pr).
- **F-ac-list-all** — Status comes from `container list --format=json` without `--all`
  (`vm_darwin.go:219-224`); `container list` hides stopped containers unless `-a/--all`
  [v: container `Sources/ContainerCommands/Container/ContainerList.swift:31`]. A stopped
  instance is therefore reported `Uninitialized`, and the next start re-imports and fails on
  `create` with the name taken [i].
- **F-ac-mounts** — `createVM` passes no `-v`/`--mount`; the template's `mounts:` (`~`,
  `/tmp/lima`, `mountType: virtiofs`) and `disk: 512GiB` are not used by the driver
  [v: `vm_darwin.go:25-56`, `templates/experimental/ac.yaml`].
- **F-ac-caps** — `createVM` adds no capabilities and keeps the default masked and read-only
  `/proc`/`/sys` paths [v: `vm_darwin.go:25-56`]; `container machine` uses
  `--cap-add ALL --masked-path NONE --read-only-path NONE` so an image's init can run as PID 1
  (F-machine). Whether systemd boots without them is [?] (Q1).
- **F-ac-entrypoint** — The entrypoint is `/lib/systemd/systemd` or `/sbin/openrc-init` by
  `DetectInitSystem`, else none ("running only vminitd") [v: `vm_darwin.go:27-37`].
- **F-ac-cidata-copy** — cidata is copied into `/mnt/lima-cidata` with `tar | container exec`
  because of "problems with virtiofs mounts" [v: `vm_darwin.go:105-140`]; what those were is
  not recorded [?] (Q2).
- **F-ac-ssh** — SSH goes to the container's own address, port 22: `networks[0].address` from
  `container list` with `/24` stripped; `StaticSSHPort`, `DynamicSSHAddress` [v:
  `vm_darwin.go:265-284`, `ac_driver_darwin.go:77,181`]. Stripping a literal `/24` breaks on
  any other prefix length [i].
- **F-ac-skip-socket** — `SkipSocketForwarding: true`, `NoCloudInit: true`; guest agent
  forwarded by the host agent (no vsock, no virtio port) [v: `ac_driver_darwin.go:181-182`].
  Effect on `docker.sock` forwarding in Docker templates is [?] (Q4).
- **F-ac-template** — `templates/experimental/ac.yaml`: `arch: aarch64` only, image
  `partner-images.canonical.com/oci/noble/current/ubuntu-ubuntu-noble-oci-arm64-root.tar.gz`
  with a fixed digest, `containerd.system/user: false` [v: read].

## Apple `container`

- **F-machine** — `container machine` runs the image's `/sbin/init` as PID 1 with all
  capabilities and no masked or read-only `/proc`/`/sys`, mounts `$HOME` read-write at the
  same path, forwards `SSH_AUTH_SOCK`, creates the host user with passwordless sudo; it is
  persistent, and `machine set` changes CPUs, memory and the home mount
  [v: container `docs/container-machine.md`].
- **F-machine-image-reqs** — A machine image needs `/sbin/init`, `/bin/sh`, `getent`,
  `date +%s`, `chown`, `mkdir`, `cp`, `tr`; the docs give an Ubuntu 24.04 Dockerfile with
  systemd and `openssh-server` [v: `docs/container-machine.md` "Bring your own image"].
- **F-create-flags** — `container create/run` take `--cap-add`, `--masked-path`,
  `--read-only-path` (experimental), `--init-image`, `--publish-socket host:container`,
  `--virtualization`; the command reference lists no rootfs or disk size option
  [v: `docs/command-reference.md:47-79`].
- **F-kernel-docker** — The default guest kernel config has what `dockerd` needs:
  `CONFIG_OVERLAY_FS`, `CONFIG_NF_TABLES`, `CONFIG_NF_NAT`, `CONFIG_BRIDGE`, `CONFIG_VETH`,
  `CONFIG_CGROUP_BPF`, `CONFIG_USER_NS`, in both `config-arm64` and `config-x86_64`
  [v: grep in `.build/checkouts/containerization/kernel/`]. Running `dockerd` in an
  instance is [?] (B6).
- **F-fork-intel** — On an Intel Mac, soylent-io/container runs `linux/amd64` containers
  (`container run alpine uname -m` prints `x86_64`) [v:
  `../containerization/openspec/changes/cli-host-defaults/tasks.md` 2.2]. Apple's
  `container` is Apple silicon only.
- **F-lima-containers** — afbjorklund/lima-containers states the image contract for
  container-based drivers: systemd or OpenRC as entrypoint, `sudo`, `sshfs`, `sshd` started on
  boot listening on 22; user, home and SSH keys provided by Lima; no cloud-init
  [v: its README].

## B0 runs (Intel Mac)

Host: MacBookPro16,2, Core i5-1038NG7, 16 GB, macOS 26.7.3 (25G342); soylent-io/container
`1.7.1-multiarch.1` (`21ae158`) run from `../container/bin` (install root `../container/`),
default kernel `vmlinuz-6.18.56-208-debug` (amd64).

- **F-b0-container-intel** — `container run alpine:3.20`: `uname -m` x86_64, kernel 6.18.56,
  DNS and HTTPS out, a `-v` virtiofs bind mount read and written both ways, `exec` into a
  detached container; about 6 s per `run` [v: 2026-12-09].
- **F-b0-list-all** — A stopped container is absent from `container list` and present in
  `container list --all` with state `stopped` [v: 2026-12-09]. Confirms F-ac-list-all.
- **F-b0-json-schema** — `container list --format=json` entries are
  `{configuration, id, status}` with `status` an object `{state, networks, startedDate}` and
  the address at `status.networks[0].ipv4Address` (`192.168.64.10/24`) [v: 2026-12-09]. The
  driver's `Container` type expects `status` as a string and `networks[].address` at the top
  level (`vm_darwin.go:209-213`), so decoding fails and every instance would show as broken
  [i: not yet run through the driver].
- **F-b0-ip-changes** — The address changes across `stop`/`start` (`.10` → `.11`) and is
  empty while stopped [v: 2026-12-09]. Answers Q9: the SSH address must be re-read after each
  start (`DynamicSSHAddress`); it cannot be cached in the instance.
- **F-b0-ext-ok** — The spike (`spike/`, PR #5279's code against `lima/v2 v2.3.1`) builds for
  `darwin/amd64` and `darwin/arm64`; `limactl info` lists `ac` with `LIMA_DRIVERS_PATH` set and
  no Lima change [v: 2026-12-09]. Confirms F-ext-vmtype. Lima v2.3.1 removed `pkg/ptr`,
  `ListSnapshots` returns `[]driver.Snapshot`, there is no `limatype.AC` (spike patches).
- **F-b0-systemd-caps** — `local/lima-ubuntu:24.04` with `--entrypoint /sbin/init`: with
  `--cap-add ALL --masked-path NONE --read-only-path NONE` systemd is `running` within 1 s and
  `ssh` is active; without them systemd exits: "Failed to mount tmpfs … on /run: Operation not
  permitted … Failed to mount API filesystems" [v: 2026-12-09]. Answers Q1 (first half):
  the flags are required (D-create-not-machine).
- **F-b0-lima-downloads** — Lima v2.3.1 downloads `images[]` itself into `<instance>/image`
  before the driver starts, unless `image` or `disk` exists (`pkg/instance/start.go:111-161`);
  any `scheme://` location passes validation (`pkg/limayaml/validate.go:563`). The spike writes
  an `image` placeholder in `Create()` for `oci://` locations [v: read, run]. The PR's own
  `EnsureFs` downloads a second copy to `basedisk` [i].
- **F-b0-ssh-loopback** — The PR's `SSHAddress()` returns `"127.0.0.1"`: Lima reached the
  Mac's own sshd (Remote Login on), was refused, and pinned the Mac's host key in the
  instance's `ssh.known_hosts` [v: `ha.stderr.log`, 2026-12-09]. Fixed in the spike: the
  container's address from `container list`.
- **F-b0-boot-order** — With NoCloudInit, Lima's `00-systemd-user-group.sh` runs before the
  user exists (the PR's `02-no-cloud-init-setup.sh` sorts after it); the PR's
  `00-disable-networkd-wait-online.sh` masks `systemd-logind`, which makes
  `20-rootless-base.sh` fail; `boot.sh` ran before dbus was up ("Failed to connect to bus").
  Any failed script makes `boot.sh` exit 1 and the driver stops the instance [v: 2026-12-09].
  Spike fixes: rename to `00-00-…`, keep logind, `systemctl is-system-running --wait` first.
- **F-b0-ntp** — Lima's `00-check-rtc-and-wait-ntp.sh` waits up to ~60 s for NTP and fails:
  there is no `/dev/rtc0` and `systemd-timesyncd` has `ConditionResult=no` in a container.
  The guest clock is within 1 s of the host (vminitd) [v: 2026-12-09]. The spike ships a
  driver script of the same name that exits 0; it overrides Lima's, but the file in
  `cidata/` is Lima's longer file overwritten in place without truncation (2776 bytes, the
  spike's script first) [v: `wc -c`] — an upstream bug to report, and a reason not to rely on
  same-name overrides.
- **F-b0-instance-up** — Third start (before F-b0-ga-sock's fix): all boot scripts pass; `limactl shell` as uid 501 with
  passwordless `sudo`, x86_64, HTTPS out; SSH to `192.168.64.18:22`; about 60 s per start,
  most of it waiting for the guest agent [v: 2026-12-09].
- **F-b0-ga-sock** — The instance came up `degraded` ("guest agent does not seem to be
  running"): Lima's external-driver server binds its own proxy on `ga.sock` whenever the
  driver's `GuestAgentConn` returns a connection type other than `"unix"`
  (`pkg/driver/external/server/methods.go:94-125`), even with no connection, while the host
  agent's SSH forward already holds `ga.sock` ("bind: address already in use"). The PR returned
  `nil, "", nil`; returning `nil, "unix", nil` fixes it [v: run 2026-12-09]. Upstream: the
  server should skip the proxy when the connection is nil.
- **F-b0-inet-diag** — With the guest agent connected, no ports are forwarded: the guest
  agent lists sockets only through netlink `SOCK_DIAG`
  (`pkg/guestagent/sockets/sockets_linux.go:100`), and container's default kernel (kata
  `vmlinuz-6.18.56-208-debug`) has `# CONFIG_INET_DIAG is not set`, so `Info` and events are
  empty, with no error [v: `/proc/config.gz`, guest agent debug log]. Guest ports are reachable
  at the container's address from the Mac [v: curl]. Containerization's own kernel config has
  `CONFIG_INET_DIAG=y` (`kernel/config-*`); with the Intel port's bzImage
  (`../containerization/kernel/vmlinuz-x86_64`, 6.18.5) passed as `container create --kernel`,
  a guest `http.server` on 8091 answers on the Mac's `127.0.0.1:8091` within 3 s
  ("Forwarding TCP from 0.0.0.0:8091") [v: run 2026-12-09]. Upstream: a `/proc/net/tcp`
  fallback in the guest agent.
- **F-b0-orphan** — The VM lives in container's daemon, not in the driver process: when the
  host agent dies, `limactl stop -f` (`instance.StopForcibly`) kills the driver and cleans
  files but leaves the container running, and Lima then reports `Running` from the driver and
  refuses to start. Spike fix: `InspectStatus` reports `Stopped` when the container runs and
  `HostAgentPID == 0`; `Start` restarts such a container [v: run 2026-12-09].
- **F-b0-cidata-mount** — cidata mounted read-only
  (`--mount type=virtiofs,source=<inst>/cidata,target=/mnt/lima-cidata,readonly`) works:
  `boot.sh` runs from it, the mount is `ro`, start to READY 9.8 s [v: run 2026-12-09]. Answers Q2.
- **F-b0-shell** — `limactl shell`: the host user (uid 501), home `/home/<user>.guest`, passwordless
  `sudo`, DNS via the vmnet gateway `192.168.64.1`, HTTPS out; no host mounts (none passed,
  F-ac-mounts) [v: run 2026-12-09].
- **F-b0-host-address** — `host.lima.internal` is `192.168.5.2` (Lima's user-mode network
  address), which does not exist on vmnet; the Mac answers on the gateway `192.168.64.1`
  [v: TCP probe to the Mac's sshd from the guest].
- **F-b0-cycle** — `limactl stop`: Lima `Stopped`, container `stopped`; `limactl start`: READY in
  5.9 s without recreating, home kept, address changed `.25` → `.26` and Lima followed it;
  `limactl delete`: container removed, image kept [v: run 2026-12-09].
- **F-b0-start-times** — Fresh instance from a local image to READY: 8.7–9.8 s with the
  Containerization kernel; restart 5.9 s [v: `time`].
- **F-b0-stop-on-exit** — When the host agent exits, the driver stops the container
  (`provisionVM`'s goroutine), and the driver process ignored SIGTERM until SIGKILL 19 s later;
  `limactl list` showed `Running` for the stopped container [v: 2026-12-09].

## B2

- **F-b2-validate-panic** — `limactl create` panics with a nil pointer in
  `limayaml.warnExperimental` (`pkg/limayaml/validate.go:747`, via `validate.go:465`) when the
  template has no `mountType`. Corrected in B6: the cause is not the driver's error but that
  Lima v2.3.1 never calls a driver's `FillConfig` (no call site in `pkg/` or `cmd/`) and has
  no `mountType` default for an external vmType (`pkg/limayaml/defaults.go:715`), so
  `mountType` stays nil (F-b6-fillconfig) [v: `limactl create`, grep]. Upstream bug; every `ac`
  template sets `mountType`. Corrected again in B8 (F-b8-configure): the driver's error after
all; Lima 2.3 has no `FillConfig`.

## B3

- **F-b3-cpus** — With `cpus: 2` the guest's `nproc` is 3 (an alpine container with 4 showed
  5); memory 2 GiB shows as 2100 MiB total [v: run 2026-12-09]. Where the extra vCPU comes
  from is [?].
- **F-b3-times** — `templates/ac.yaml` with Containerization's kernel on the Intel Mac: fresh
  start to READY 16.9 s (image local), restart 7.7 s, restart after a killed host agent 9.8 s
  [v: `time`, 2026-12-09].

## B4

- **F-b4-driver-logs** — An external driver's log lines from `Start` and later go only to
  `<instance>/driver.stderr.log`; lines from `FillConfig` and `Validate`, which `limactl` calls
  in its own process, reach the user's terminal [v: run 2026-12-10].

## B5

- **F-b0-load** — Load test (B0 2.6, `spike/hack/loadtest.sh`): two CPU spinners and a 512 MB
  `dd conv=fsync` loop in the guest, probes every minute, on the Intel Mac with
  container 1.7.1-multiarch.1: 51 minutes, 0 failures, `limactl shell` 0.4–1.8 s,
  `container exec` 0.15–0.5 s. Stopped at minute 51 because of F-b5-discard [v: log
  2026-12-10]. No freeze seen (Q5, partly).
- **F-b5-discard** — The container's root disk is a sparse file on the Mac that grows with
  every block the guest writes and never shrinks on its own: after 51 minutes of rewriting a
  512 MB file it was 58 GB while the guest's `/` used 783 MB, and the Mac's disk was full.
  `fstrim /` in the guest (`discard_max_bytes` 550829555712) shrank it to 633 MB [v: `du`,
  `df`, 2026-12-10]. The driver's `boot.Linux/05-ac-discard.sh` remounts `/` with `discard`.
- **F-b5-boot-stages** — Lima runs `boot.essential.Linux/*` before `boot.Linux/*`; Lima's
  `10-alpine-prep.sh` (essential) runs `usermod` on the Lima user, so the no-cloud-init user
  setup must be an essential script. A driver can ship one: `BootScripts()` names of the form
  `boot.<stage>/<script>` are accepted [v: `pkg/cidata/cidata.go:465-480`, run].
- **F-b5-alpine-acpid** — Lima's Alpine prep runs `rc-update add acpid` and starts it; the
  service needs OpenRC's `dev`, which an Apple container does not have (vminitd sets up
  `/dev`). The Alpine image ships a no-op `acpid` service [v: run].
- **F-b5-modules-load** — `systemd-modules-load.service` fails in every systemd image (no
  `/lib/modules`; the kernel has no loadable modules), so systemd reports `degraded`; masked in
  the images [v: `systemctl --failed`].
- **F-b5-fedora** — Fedora 45's container image has no `/etc/sysctl.d`, which Lima's
  `20-rootless-base.sh` writes to; and its systemd was not answering on the bus when
  `lima-init` first asked, so `is-system-running --wait` returned at once; `lima-init` now
  retries until systemd answers [v: run].
- **F-b5-image-build** — `make images` on acola-builder: five images, two arches each, about
  10 minutes; archives 37 MB (Alpine) to 181 MB (Fedora) [v: 2026-12-10]. Buildah inside an
  acola session fails: acola's user namespace maps one UID (`lchown /etc/shadow: invalid
  argument`), so images build over plain SSH.
- **F-b5-pam-systemd** — With `--no-install-recommends` (Debian, Ubuntu) and Fedora's minimal
  install, `pam_systemd.so` is missing (`libpam-systemd`, `systemd-pam`), so logins get no
  `XDG_RUNTIME_DIR` and `user@<uid>.service` fails ("Trying to run as user instance, but
  $XDG_RUNTIME_DIR is not set"): no systemd user session, which rootless Docker needs. Added to
  the images; all four systemd images then boot `running` with no failed units [v: run
  2026-12-10].
- **F-b5-boot-times** — Lima-ready images on the Intel Mac with Containerization's kernel, to
  READY: Ubuntu 26.04 35 s, Ubuntu 24.04 51 s, Debian 13 29 s, Fedora 45 31 s, Alpine 3.24 14 s
  (first start of each, image local) [v: `hack` boot test, 2026-12-10].
- **F-b5-ghcr** — `skopeo copy --all` from acola-builder published `alpine`, `debian`,
  `fedora` and `ubuntu` (24.04, 26.04) under `ghcr.io/soylent-io/lima-driver-ac/`; new
  packages are private and not linked to the repository until changed in each package's
  settings (no API for visibility) [v: `gh api orgs/soylent-io/packages`].

## B6

- **F-b6-fillconfig** — Lima v2.3.1 does not call `FillConfig` on any driver: defaults a driver
  sets there never apply [v: `grep -rn "\.FillConfig("` in `pkg/` and `cmd/`: none].
  Superseded by F-b8-configure: the method no longer exists in Lima 2.3.
- **F-b6-socket** — With `SkipSocketForwarding` off, Lima forwards `docker.sock` over SSH to
  `<instance>/sock/docker.sock`; the Docker CLI on the Mac runs containers, builds and
  publishes ports through it [v: run 2026-12-10]. Answers Q4.
- **F-b6-modules-builtin** — Docker's `dockerd-rootless-setuptool.sh` requires `nf_tables` in
  `/proc/modules` or `/lib/modules/$(uname -r)/modules.builtin` (moby
  `contrib/dockerd-rootless-setuptool.sh:196`); container's kernels have neither (no module
  support, built-in netfilter). The driver's `05-ac-modules-builtin.sh` lists the built-in
  netfilter, bridge, overlay and veth modules that `/proc/config.gz` reports [v: run].
- **F-b6-tun** — vminitd creates `/dev/net/tun` with mode 600, so rootlesskit's network
  (`gvisor-tap-vsock`, slirp4netns) fails for the user ("open: Permission denied"); `lima-init`
  makes it 666, as distros do [v: `stat`, run].
- **F-b6-docker** — On the Intel Mac with Containerization's kernel, from
  `templates/ac-docker-rootful.yaml`, `ac-docker.yaml`, `ac-containerd.yaml` on the Ubuntu
  26.04 image: READY in 228 s, 185 s, 151 s (Docker installed at provision);
  `docker run hello-world`, `docker build`, and `-p` ports on the Mac's `127.0.0.1` (within
  1 s) for rootful and rootless; `nerdctl run hello-world` rootless [v: run 2026-12-10].

## B8

- **F-b8-configure** — Lima v2.3 removed `Driver.FillConfig` and merged it into `Configure`
  (Lima's `website/content/en/docs/releases/breaking.md`); built-in drivers fill `vmType` and
  `mountType` there (`pkg/driver/vz/vz_driver_darwin.go` `fillConfig`), and the external
  server returns the instance JSON the driver changed (`pkg/driver/external/server/methods.go`
  `Configure`). `limayaml.Validate(..., warn=true)` runs after `Configure`
  (`pkg/instance/create.go:96-100`). The `FillConfig` this driver took from PR #5279 was dead
  code, so `mountType` stayed nil; the driver now fills its defaults in `Configure`
  [v: `TestConfigureFillsDefaults`]. Not a Lima bug; dropped from B9.
- **F-b8-install-paths** — Lima finds an external driver in `<prefix>/libexec/lima` and, for
  Homebrew, `<prefix>/lib/lima`, for each prefix of `limactl` (its `argv[0]` directory and
  resolved path), and templates in `<prefix>/share/lima/templates`
  (`pkg/usrlocal.LibexecLima`, `ShareLima`, `pkg/templatestore`) [v: a `make dist` tarball
  extracted next to a `limactl` symlink: `vmTypes` lists `ac`, `template:ac` and
  `template:ac-docker` resolve].
- **F-b8-ntp-override** — An instance failed to boot: Lima's own `00-check-rtc-and-wait-ntp.sh`
  ran instead of the driver's script of the same name (`systemctl stop systemd-timesyncd`:
  "Unit not loaded"). Lima 2.3 adds both to the cidata layout, sorts it with an unstable sort
  and writes without truncation (F-b0-ntp), so which one survives varies between runs
  [v: `~/.lima/<inst>/cidata/boot.Linux/00-check-rtc-and-wait-ntp.sh` held Lima's script,
  2026-12-10]. The driver no longer ships it as a boot script; `Start` overwrites the file in
  `<instance>/cidata` (Lima writes cidata before calling the driver) [v: READY, the guest's
  `/mnt/lima-cidata` copy is the driver's]. Upstream fix: lima-vm/lima#5993.

## B7

- **F-b7-proxy** — Lima's template test found that proxy variables in the guest pointed at
  Lima's user-mode host address (`networks.SlirpGateway`, 192.168.5.2): Lima replaces
  `localhost` in `*_proxy` with it. For an Apple container the Mac is the vmnet gateway.
  `Start` now rewrites Lima's user-mode address in the instance's `cidata` (`lima.env`
  `LIMA_CIDATA_SLIRP_GATEWAY`, `etc_environment` proxy URLs) to the container's gateway after
  `startVM` and before `boot.sh` reads them, so Lima's own `06-etc-hosts.sh` and
  `07-etc-environment.sh` write the right values and provisioning sees them too (the boot
  scripts that patched `/etc/hosts` and `/etc/environment` afterwards are gone)
  [v: `host.lima.internal`, `ftp_proxy` and the cidata files carry 192.168.64.1, 2026-12-10].
- **F-b7-hostip** — Lima's `hack/test-templates.sh` takes the first macOS interface with an
  address as the host's LAN IP; on this Mac that is Thunderbolt Bridge (172.16.0.1, no link),
  which the Mac cannot reach even for its own listener. The wrapper uses the default route's
  interface instead [v: Python listener on 0.0.0.0, curl to each address].
- **F-b7-first-conn-hang** — Open. In Lima's template test the first connection to a newly
  forwarded container port (`nerdctl`/`docker run -p`, TCP or UDP), made as soon as the
  container starts, hangs: Lima opens the host listener and a gRPC tunnel
  (`tcp-127.0.0.1:8080-1`) that does not complete; that tunnel closed only hours later when
  other traffic used the port. Later connections work, and the port works from the guest
  [v: 5 of 6 test runs on 2026-12-10, kept instance with `AC_KEEP=1`]. Not reproduced by hand
  (with an image already pulled, or with no backend listening: the close propagates). Lima's
  own vmTypes reach the guest agent over vsock; `ac` uses `ga.sock` forwarded over SSH. Next:
  run the test with `LIMA_SSH_PORT_FORWARDER=true`, and a `vz` template through the same
  harness, to tell an `ac`-specific cause from a Lima one. Still there with soylent-io/container
  1.7.1-multiarch.3 (pinned vmnet bridges, default kernel with `CONFIG_INET_DIAG`), so not
  the network bug apple/container#2051 [v: 3 of 3 templates, 2026-12-10]. Narrowed down
  (2026-12-10): `ac`-specific, Lima's own `vz` passes the same test on this Mac (default.yaml
  renamed, so the vsock check is skipped); it also hangs with Lima's SSH port forwarder
  (`LIMA_SSH_PORT_FORWARDER=true`), so not the gRPC tunnel; inside the guest the first request
  to the published port succeeds at once. What both forwarders share on `ac` and not on `vz` is
  SSH to the container's address over vmnet (guest `eth0` MTU 1280). Next: capture packets on
  the vmnet bridge and the guest's `eth0` during a hang.
- **F-b7-default-kernel** — soylent-io/container 1.7.1-multiarch.3's default kernel
  (Containerization's 6.18.67) has `CONFIG_INET_DIAG`: `template:ac` without
  `vmOpts.ac.kernel` forwards a guest listener on 8091 to `127.0.0.1:8091` [v: 2026-12-10].
  The driver no longer warns when `vmOpts.ac.kernel` is unset; docs/ac.md says which
  `container` and kernel to use, with Apple's `container` on Apple silicon (untested, Q8).

