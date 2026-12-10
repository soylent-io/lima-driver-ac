## Why

Colima and most Lima users run Docker or containerd in the instance. Block B6 of
`openspec/reference/ac-driver/README.md`: templates for rootless Docker, rootful Docker and
containerd on `ac`, with `docker.sock` reaching the Mac (Q4: the driver declares
`SkipSocketForwarding`, F-ac-skip-socket) and the kernel features Docker needs
(F-kernel-docker).

## What Changes

- `templates/ac-docker.yaml`, `ac-docker-rootful.yaml`: `base: [template:docker]` /
  `[template:docker-rootful]` (Lima's own provisioning: get.docker.com, the socket
  forwards, probes) with `vmType: ac` and the B5 Ubuntu image (repository: lima-driver-ac).
- `templates/ac-containerd.yaml`: Lima's rootless containerd and nerdctl (`containerd.user`).
- The driver stops declaring `SkipSocketForwarding`, so Lima forwards guest sockets over SSH.
- Docs: Docker on `ac`, the kernel needed for published ports.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ac-driver`: Docker and containerd templates; guest sockets forwarded.

## Impact

- lima-driver-ac: `templates/`, `pkg/driver/ac`, `docs/ac.md`.
