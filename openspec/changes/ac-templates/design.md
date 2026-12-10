## Context

- Lima's `docker.yaml` and `docker-rootful.yaml` install Docker at provision time from
  get.docker.com, forward `docker.sock` with `portForwards[].guestSocket`, and probe for
  `dockerd`/`rootlesskit`; they take their images from `template:_images/ubuntu-lts`.
- Lima merges a template's `base`: the child's `images` come first, so the driver's `oci://`
  reference is the first entry for the arch (B2 `ociRef`); `mounts` merge by mount point.
- The host agent skips guest-socket forwards when the driver declares `SkipSocketForwarding`
  (F-ac-skip-socket); SSH to the container works (B3), so the SSH forward Lima uses for other
  drivers should work.
- Containerization's kernel config has overlayfs, nftables, NAT, bridge, veth, cgroup BPF
  (F-kernel-docker); published container ports reach the Mac through Lima's port forwarding,
  which needs `CONFIG_INET_DIAG` (F-b0-inet-diag).

## Goals / Non-Goals

**Goals:** `docker run`, `docker run -p`, `docker build` from the Mac through the forwarded
socket, rootless and rootful; `nerdctl run` in the containerd template.

**Non-Goals:** Docker preinstalled in an image (provisioning keeps Lima's behaviour and versions);
Kubernetes; Colima (B10).

## Decisions

- **T1 — `base:` Lima's templates, override only the driver and image.** Lima's provisioning,
  probes, socket paths and messages stay Lima's and follow its releases.
- **T2 — socket forwarding on.** `SkipSocketForwarding` is removed from the driver's features;
  checked with `docker.sock`.
- **T3 — kernel in docs, not in templates.** A kernel path is machine-specific; the templates
  keep the commented `vmOpts.ac.kernel`, and the docs say that published ports need it.

## Risks / Trade-offs

- [Rootless Docker needs user namespaces, `newuidmap` and a systemd user session in the
  container] → `container machine`'s flags give all capabilities; checked by running it.
- [get.docker.com changes] → same exposure as Lima's own templates.
