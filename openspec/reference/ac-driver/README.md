# Apple Container driver for Lima — reference

Goal: `limactl start --vm-type=ac` (and through it `colima start --vm-type ac`) runs a Lima
instance as an Apple `container`, with Lima's usual user, SSH, mounts, port forwarding and
Docker/containerd templates. Hosts: Apple silicon with Apple's `container`; Intel with the
soylent-io/container fork (D-both-arch). It is not a spec: what is built is in
`openspec/specs/`, and the block in progress is its change in `openspec/changes/`.

| File | What it is | Source of truth for |
|---|---|---|
| `README.md` | this page: rules, blocks in order of work, open questions | the order and the scope |
| `findings.md` | what the code and upstream say today, with how each point was checked | the starting state |
| `decisions.md` | choices that span blocks | the choices |

Marks: **[v]** checked, with how; **[i]** inferred; **[?]** to check.

## Rules

- **One repository for the driver.** `soylent-io/lima-driver-ac` (here). Changes needed in
  `container` land in `soylent-io/container` (and are offered upstream when arch-neutral);
  changes needed in Lima or Colima go upstream as PRs. A change names the repository of
  each task.
- **No Lima fork.** The driver builds against a released `github.com/lima-vm/lima/v2`
  (D-lima-version); anything Lima must change is an upstream PR, not a patch here.
- **Credit the existing work.** The starting code is afbjorklund's and Nachiket-Roy's
  (F-pr3839, F-pr5279); D-attribution says how it is kept.
- **Host claims need that host.** A task that boots an instance is done only when run on the
  host it names. The development Mac is Intel (MacBookPro16,2, macOS 26.7.3); Apple silicon
  runs need another machine (Q8).
- **Ids are slugs**, not sequence numbers: findings `F-<slug>`, decisions `D-<slug>`, open
  questions `Q<n>` (fixed list below; a new question takes the next free number in the
  same commit that adds it).
- **No status column.** Progress is a change's `tasks.md`. A row links its change while open
  and the archive once merged.

## Blocks, in order of work

| # | Block | Repo | Needs | Change |
|---|---|---|---|---|
| B0 | Spike: build PR #5279's `ac` driver out of tree against Lima v2.3.1; start an Ubuntu instance on Intel (soylent-io/container) and on Apple silicon; record what breaks. Answers Q1, Q2, Q5 | lima-driver-ac | — | [`ac-spike`](../../changes/archive/2026-12-10-ac-spike/) (archived) |
| B1 | Repository: Go module, `cmd/lima-driver-ac`, `pkg/driver/ac`, Makefile (`build`, `install` to `libexec/lima`, `lint`), golangci-lint; driver code imported with its history (D-attribution); boot scripts shipped through `BootScripts()` (F-ext-bootscripts) | lima-driver-ac | B0 | [`ac-repo`](../../changes/archive/2026-12-09-ac-repo/) (archived) |
| B2 | Images instead of `image import`: instances start from OCI images pulled by `container` (D-oci-images); `images:` in templates name OCI references per arch; create flags and `/sbin/init` (moved from B3: F-b0-systemd-caps) | lima-driver-ac | B1 | [`ac-oci-images`](../../changes/archive/2026-12-09-ac-oci-images/) (archived) |
| B3 | Lifecycle: status from `container list --all` in 1.7's shape (F-ac-list-all, F-b0-json-schema), SSH address and guest-agent socket (F-b0-ssh-loopback, F-b0-ga-sock), orphans (F-b0-orphan), boot scripts (F-b0-boot-order, F-b0-ntp, F-b0-host-address), kernel option for port forwarding (F-b0-inet-diag), root disk (Q7) | lima-driver-ac | B2 | [`ac-lifecycle`](../../changes/archive/2026-12-09-ac-lifecycle/) (archived) |
| B4 | Mounts and cidata: Lima mounts as `container` virtiofs mounts at create; cidata mounted instead of copied (Q2, Q3, F-ac-cidata-copy) | lima-driver-ac | B3 | [`ac-mounts`](../../changes/archive/2026-12-10-ac-mounts/) (archived) |
| B5 | Images: publish Lima-ready images (systemd or OpenRC, `sshd`, `sudo`, `sshfs`) for Ubuntu 26.04 and 24.04, Debian 13, Fedora 45, Alpine 3.24, `linux/arm64` and `linux/amd64`, built with Buildah on the build host (F-lima-containers, F-machine-image-reqs) | lima-driver-ac | B2 | [`ac-images`](../../changes/archive/2026-12-10-ac-images/) (archived) |
| B6 | Templates: Docker (rootless, rootful) and containerd on Lima's own templates (`base:`); guest socket forwarding for `docker.sock` (Q4, F-ac-skip-socket); kernel features for Docker (F-kernel-docker) | lima-driver-ac | B4, B5 | [`ac-templates`](../../changes/archive/2026-12-10-ac-templates/) (archived) |
| B7 | Tests and CI: unit tests; Lima's `hack/test-templates.sh` and port-forwarding test with `LIMA_DRIVERS_PATH`; self-hosted runners and Apple silicon runs skipped (Q8); the 4-hour load run dropped (2026-12-10, on request) | lima-driver-ac | B3 | done 2026-12-10 without a change: CI on both arches, `make test-templates` (F-b7-proxy, F-b7-hostip); F-b7-first-conn-hang resolved (test-side) |
| B8 | Release: binaries for `darwin/arm64` and `darwin/amd64`, Homebrew formula or tap, docs (install into `libexec/lima` or `LIMA_DRIVERS_PATH`) | lima-driver-ac, homebrew-tap | B6, B7 | [`ac-release`](../../changes/archive/2026-12-10-ac-release/) (archived) |
| B9 | Upstream: report on lima#3788; agree on name and home (Q6); offer as Lima's AC driver or list it in Lima's driver docs | lima | B8 | [`ac-upstream`](../../changes/ac-upstream/) |
| B10 | Colima: `--vm-type ac` (colima#1335) | colima | B8 | [`ac-colima`](../../changes/archive/2026-12-12-ac-colima/) (archived) |
| B11 | Guest kernel with `CONFIG_INET_DIAG` built and released here (moved from soylent-io/containerization; Apple keeps Kata's kernel) | lima-driver-ac | B7 | [`ac-kernel`](../../changes/archive/2026-12-12-ac-kernel/) (archived) |

Why this order:

- **B0 first.** Nobody has run the driver against Lima v2.3 or `container` 1.x; the spike
  says how much of PR #5279 survives and answers the questions that shape B2–B4.
- **B2 before B3.** `image import` does not exist (F-ac-image-import), so nothing past the
  first `limactl start` works until instances start from OCI images.
- **B5 apart from B2.** B2 can use one hand-built image; publishing the image set is its own
  work and only gates the templates (B6).
- **B8–B10 before B7** (2026-12-10, reordered on request): the release and upstream work
  go first; B7's CI and long runs follow and gate the next release.
- **B9, B10 last.** Upstream asks for something that works (lima#5279 review); Colima
  builds on a released Lima driver.

Out of scope: one VM per Docker container (Lima runs one instance as one VM, F-design-one-vm);
a Docker API on Apple `container` (socktainer's job); snapshots and GUI (not offered by
`container`).

## Open questions

| Q | Question | Blocks | How to answer |
|---|---|---|---|
| Q1 | Does a systemd image boot as an Apple container with `container machine`'s flags, and does Lima's `boot.sh` finish (user, SSH, guest agent)? | B0, B3 | **Answered on Intel:** the flags are required (F-b0-systemd-caps); `boot.sh` finishes after the spike fixes (F-b0-boot-order, F-b0-ntp). Apple silicon skipped (Q8) |
| Q2 | Can the cidata directory be mounted (virtiofs, read-only) now, or is copying it still needed (F-ac-cidata-copy)? | B0, B4 | **Answered:** a read-only virtiofs mount works (F-b0-cidata-mount) |
| Q3 | How do Lima mounts map: `-v` at create time (mounted before init) with a mount type Lima treats as already mounted, like `wsl2`, or virtiofs tags that Lima's `05-lima-mounts.sh` mounts? | B4 | **Answered:** `--mount type=virtiofs` at create; Lima's script mounts virtiofs only for `vz` (`ac-mounts` design) |
| Q4 | Why does the driver set `SkipSocketForwarding`, and does Lima's SSH socket forwarding of `docker.sock` work without it? `--publish-socket` as fallback | B6 | **Answered:** with the flag off Lima forwards `docker.sock` over SSH (F-b6-socket); why the PR set it is unknown |
| Q5 | Do the freezes the Colima maintainer saw on `container` 1.0 (F-colima) reproduce with a long-running instance? | B0, B7 | **Partly:** none in 51 minutes under load on Intel with 1.7.1-multiarch.1 (F-b0-load); a 4-hour run in B7 |
| Q6 | Name and home upstream: `ac` or `apple`; external repo or in tree (F-pr5279) | B9 | asked on lima#3788 (2026-12-10), waiting |
| Q7 | How is the instance's disk sized? `container` has no rootfs size flag in the command reference (F-create-flags) | B3 | **Answered:** fixed by `container` (sparse ext4, 504 GiB seen); Lima's `disk:` is ignored (`ac-lifecycle` design) |
| Q8 | Which Apple silicon Mac runs B0's and B7's checks, and can it be a self-hosted runner? | B0, B7 | **Skipped** (2026-12-10): no Apple silicon Mac available; GitHub's macOS runners cannot start Virtualization.framework VMs. Apple silicon support is built and packaged but untested |
| Q9 | Does the container keep its IP across stop/start, or must Lima re-query it (`DynamicSSHAddress`)? | B3 | **Answered:** it changes on every start; re-read it after start (F-b0-ip-changes) |
