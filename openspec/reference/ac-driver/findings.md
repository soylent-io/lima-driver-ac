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
