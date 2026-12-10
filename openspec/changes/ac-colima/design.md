## Context

- Colima writes its own Lima YAML (`environment/vm/lima/yaml.go`), boots its own disk images
  with the runtime preinstalled (colima-core, per runtime and arch), adds a Lima additional disk
  for runtime data, a `user-v2` network, and vmnet or VZNAT for `--network-address`.
- An `ac` instance starts from an OCI image, has no additional disks, is on `container`'s
  network with its own address, and supports virtiofs and reverse-sshfs mounts.

## Decisions

- **C1 — images with the runtime preinstalled.** Colima's runtimes configure an installed
  runtime; they do not install it. `ubuntu:26.04-docker` is built on `ubuntu:26.04` with Docker's
  packages (`containerd.io` provides `/etc/containerd/config.toml`, which Colima replaces).
  Published as a tag of the public `ubuntu` package.
- **C2 — docker and none only.** containerd (nerdctl, buildkit), incus and k3s need more in the
  image and more checks; rejected with an error for now.
- **C3 — data on the root disk.** No Lima additional disk; `colima delete` removes the data.
- **C4 — no Colima network options.** `--network-address` and bridged mode are rejected; the
  instance already has an address on `container`'s network; ports reach the Mac through Lima's
  forwarding (needs `CONFIG_INET_DIAG`).
- **C5 — upstream rules.** Colima requires DCO sign-off and LLM disclosure, and wants an issue
  first for features (#1335 exists; the maintainer plans his own Apple container work). The PR is
  opened by the user.
