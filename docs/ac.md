# vmType: ac

> **Warning:** experimental.

`ac` runs a Lima instance as an Apple container: one Virtualization.framework VM created by
`container` from an OCI image, with the image's `/sbin/init` as PID 1.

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
Lima's port forwarding, which needs `vmOpts.ac.kernel` (below).

`mountType` defaults to `virtiofs`.

## Options

```yaml
vmOpts:
  ac:
    kernel: "~/containerization/kernel/vmlinuz-x86_64"
```

`kernel` is passed to `container create --kernel`. Lima's guest agent finds listening ports
through netlink `sock_diag`, which needs `CONFIG_INET_DIAG`; container's default kernel does
not have it, so without this option guest ports are not forwarded to the Mac (they are still
reachable at the instance's address). Containerization's `kernel/` config enables it.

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
- **Stopping:** the VM runs in `container`'s daemon, not in Lima's processes. If Lima's host
  agent dies, the container keeps running; `limactl list` shows the instance `Stopped` and
  `limactl start` restarts it.
- **Clock:** set from the host by `container`; Lima's NTP wait is skipped.

## Colima

Colima's `--vm-type ac` (branch `vm-type-ac` of soylent-io/colima, proposed for
abiosoft/colima#1335) runs the Colima VM through this driver, with the `docker` or `none`
runtime:

```bash
colima start --vm-type ac --runtime docker
```

It starts from `ubuntu:26.04-docker` (Colima expects the runtime preinstalled), keeps container
data on the instance's root disk, and uses `container`'s network.

