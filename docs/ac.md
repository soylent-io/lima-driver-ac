# vmType: ac

> **Warning:** experimental.

`ac` runs a Lima instance as an Apple container: one Virtualization.framework VM created by
`container` from an OCI image, with the image's `/sbin/init` as PID 1.

## Which `container`

The driver runs every instance with the `container` CLI on `PATH`: Apple's
[`container`](https://github.com/apple/container/releases) 1.7.1 or later on Apple silicon,
[soylent-io/container](https://github.com/soylent-io/container/releases) 1.7.1-multiarch.3 or later
on Intel.

**Not tested on Apple silicon:** no Apple silicon Mac was available (Q8 in
[the plan](../openspec/reference/ac-driver/README.md)); the arm64 driver, images and kernel are
built and published, but untested.

### Guest kernel

Lima's port forwarding needs a guest kernel with `CONFIG_INET_DIAG` (its guest agent finds
listening ports through netlink `sock_diag`, lima-vm/lima#5992). Kata's kernel, which
`container` installs, lacks it, and Apple keeps Kata's kernel
([apple/container#2632](https://github.com/apple/container/pull/2632) declined). So the driver
boots each instance with this repository's own guest kernel: Containerization's config, built
and released from `kernel/` (`kernel-6.18.67-ac.1`). On the first `limactl start` it downloads
the archive for the Mac's arch, checks its pinned digest and keeps the kernel in
`~/Library/Caches/lima-driver-ac/kernel/`. Nothing is needed on the `container` side.

`vmOpts.ac.kernel` (see [Options](#options)) sets another kernel, or `container` for
`container`'s default kernel; without `CONFIG_INET_DIAG` guest ports are then reachable only at
the instance's own address, not at `127.0.0.1` on the Mac. The driver's own kernel is no longer
needed once Kata's kernel has `CONFIG_INET_DIAG`
([kata-containers#14669](https://github.com/kata-containers/kata-containers/pull/14669), open)
and `container` moves to that Kata release.

### Network

Apple's `container` does not pin vmnet bridges: on macOS 26 a network can lose its route to the
Mac ([apple/container#2051](https://github.com/apple/container/issues/2051)).
`container system stop` and `container system start` recover it. Fixed by
[apple/container#2357](https://github.com/apple/container/pull/2357) and
[#2633](https://github.com/apple/container/pull/2633) (open; in soylent-io/container), and in the
macOS 27.3 beta.

## Images

`images[].location` is an OCI reference with the `oci://` scheme, one per arch; Lima does not
download it, `container` pulls it on first start. The image must be Lima-ready: `/sbin/init`
(systemd or OpenRC), `bash`, `sshd`, `sudo`, `sshfs`, `useradd`, `iptables`, `rsync`, `ip`.

This repository builds them for `linux/amd64` and `linux/arm64`, as
`ghcr.io/soylent-io/lima-driver-ac/<distro>:<version>`:

| Template | Image |
|---|---|
| `templates/ac.yaml` | `ubuntu:26.04` |
| `templates/ac-ubuntu-24.04.yaml` | `ubuntu:24.04` |
| `templates/ac-debian-13.yaml` | `debian:13` |
| `templates/ac-fedora-45.yaml` | `fedora:45` |
| `templates/ac-alpine-3.24.yaml` | `alpine:3.24` (OpenRC) |
| (Colima, `--vm-type ac --runtime docker`) | `ubuntu:26.04-docker`: `ubuntu:26.04` with Docker Engine |

`make images` builds them with Buildah on a Linux host (`IMAGE_HOST`, default
`acola-builder`) over SSH into `dist/images/<distro>-<version>.tar`, one multi-arch OCI
archive each; `container image load -i` takes them. `make publish-images` pushes them from that
host (`skopeo login ghcr.io` there first).

The container is created with `container machine`'s flags
(`--cap-add ALL --masked-path NONE --read-only-path NONE`) so that systemd can run.
Deleting the instance keeps the image.

## Docker and containerd

| Template | |
|---|---|
| `templates/ac-docker.yaml` | rootless Docker (Lima's `template:docker`) |
| `templates/ac-docker-rootful.yaml` | rootful Docker (Lima's `template:docker-rootful`) |
| `templates/ac-containerd.yaml` | rootless containerd and nerdctl |

The Docker templates take Lima's own provisioning and socket forward
(`<instance>/sock/docker.sock`). Ports published with `docker run -p` reach the Mac through
Lima's port forwarding, which needs a guest kernel with `CONFIG_INET_DIAG`
([Guest kernel](#guest-kernel)).

`mountType` defaults to `virtiofs`.

## Options

```yaml
vmOpts:
  ac:
    kernel: "~/path/to/vmlinuz"   # or "container" for container's default kernel
```

`kernel` is passed to `container create --kernel`. Unset, the driver uses its own guest kernel
([Guest kernel](#guest-kernel)). It applies when the instance is created.

## Mounts

With `mountType: virtiofs` (the default for `ac`), each `mounts` entry is passed to
`container create --mount type=virtiofs`, read-only unless `writable: true`; Lima's cidata is
mounted read-only at `/mnt/lima-cidata`. With `mountType: reverse-sshfs`, Lima mounts them over
SSH itself.

- Mounts are fixed when the instance is created (Virtualization.framework cannot add shares to
  a running VM). After changing `mounts`, `limactl start` warns; `limactl delete` and
  `limactl start` apply the change.
- A path with a comma cannot be mounted (`--mount` is comma-separated).
- Missing host directories are created.
- File changes made on the Mac do not raise inotify events in the guest.

## Behaviour

- **Address:** the instance has its own address on container's network; it changes on every
  start, and Lima connects to it directly (SSH port 22).
- **Disk:** the root filesystem is a sparse disk whose size `container` fixes; `disk:` in
  `lima.yaml` is ignored.
- **`host.lima.internal`:** the network's gateway, which is the Mac.
- **Proxies:** a proxy at `localhost` on the Mac is passed to the guest at the gateway's
  address; the proxy must listen there too, not only on `127.0.0.1`.
- **Stopping:** the VM runs in `container`'s daemon, not in Lima's processes. If Lima's host
  agent dies, the container keeps running; `limactl list` shows the instance `Stopped` and
  `limactl start` restarts it.
- **Clock:** set from the host by `container`; Lima's NTP wait is skipped.

## Colima

Colima's `--vm-type ac` (branch `vm-type-ac` of soylent-io/colima, abiosoft/colima#1687 for
abiosoft/colima#1335) runs the Colima VM through this driver, with the `docker` or `none`
runtime:

```bash
colima start --vm-type ac --runtime docker
```

It starts from `ubuntu:26.04-docker` (Colima expects the runtime preinstalled), keeps container
data on the instance's root disk, and uses `container`'s network.

