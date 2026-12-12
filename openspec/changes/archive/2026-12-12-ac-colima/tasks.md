## 1. Image (lima-driver-ac)

- [x] 1.1 `images/ubuntu-26.04-docker`, built for amd64 and arm64 on the build host, published as `ghcr.io/soylent-io/lima-driver-ac/ubuntu:26.04-docker` (anonymous pull: 200)

## 2. Colima (soylent-io/colima, branch vm-type-ac)

- [x] 2.1 vmType `ac`: validation, CLI, YAML, disks, image, binfmt, docs; unit tests (`validateAC`, `limaVMType`)
- [x] 2.2 Intel Mac: `colima start --vm-type ac --runtime docker` READY; `docker run hello-world`, `docker build` through the `colima-ac` context; `colima stop`/`start` keeps images; containerd, kubernetes and network address rejected with an error [v: 2026-12-10]
- [x] 2.3 `/simplify` and `/code-review` loop: four rounds, the last found no bugs (commit a74a25d)
- [x] 2.4 Upstream PR abiosoft/colima#1687 (DCO sign-off: the user's, at their request; LLM disclosure); noted on #1335
- [x] 2.5 ~~Apple silicon Mac: the same as 2.2~~ skipped: no Apple silicon Mac (Q8)
