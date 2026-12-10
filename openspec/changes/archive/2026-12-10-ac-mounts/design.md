## Context

- Lima fills `mounts[]` before the driver sees them: `location` with `~` expanded, `mountPoint`
  defaulting to the location, `writable` defaulting to false (`pkg/limayaml/defaults.go:738-800`).
- `container create --mount type=virtiofs,source=…,target=…,readonly` mounts a host directory
  (container's `Parser.swift:500-546`), set up by vminitd before the image's init runs.
- Lima's `05-lima-mounts.sh` mounts virtiofs only for `vz`; `reverse-sshfs` is done by the host
  agent over SSH and needs `sshfs` in the guest (the images have it, F-lima-containers).

## Goals / Non-Goals

**Goals:** Lima's `mounts` work for `ac` with `virtiofs` and `reverse-sshfs`; cidata mounted.

**Non-Goals:** changing mounts of an existing instance (needs a re-create; VZ has no hot-add of
shares); 9p (not on VZ); inotify forwarding (`mountInotify`).

## Decisions

- **M1 — virtiofs mounts at create.** One `--mount` per entry, in `lima.yaml` order, built by a
  pure function (`mountArgs`) so tests cover it; cidata's mount is added the same way.
- **M2 — comma check.** `container`'s `--mount` value is `key=value` pairs split on commas;
  a path with a comma cannot be expressed, so validation rejects it with the path named.
- **M3 — record and warn.** `<instance>/ac-mounts.json` holds the mount arguments the container
  was created with; at start, different arguments log a warning naming
  `limactl delete` + `limactl start` as the way to apply them. A warning, not an error: the
  instance still starts with its old mounts.
- **M4 — create missing host directories** (0755), as a writable `/tmp/lima` usually does not
  exist; read-only locations that do not exist are created too, since the share needs a
  directory.

## Risks / Trade-offs

- [virtiofs sees host permissions] → same as `vz`; read-only by default.
- [Lima changes its mount defaults] → the driver reads the filled values, not the template.
