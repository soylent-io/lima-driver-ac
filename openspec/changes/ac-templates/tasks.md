## 1. Code and templates (lima-driver-ac)

- [x] 1.1 Driver: `SkipSocketForwarding` off (T2)
- [x] 1.2 `templates/ac-docker.yaml`, `ac-docker-rootful.yaml` on Lima's templates (T1); `ac-containerd.yaml`; Docker templates set `mountType` (F-b6-fillconfig)
- [x] 1.3 `docs/ac.md`: Docker, containerd, published ports and the kernel (T3)

## 2. Checks (Intel Mac)

- [x] 2.1 `make test lint`
- [x] 2.2 Rootful: READY; from the Mac through `<instance>/sock/docker.sock`: `docker run --rm hello-world`, `docker run -d -p 8094:80 nginx` answers on `127.0.0.1:8094`, `docker build` [v: F-b6-docker]
- [x] 2.3 Rootless: READY; `docker run --rm hello-world` through the forwarded socket; needed F-b6-modules-builtin and F-b6-tun [v: F-b6-docker]
- [x] 2.4 containerd: `nerdctl run --rm hello-world` in the guest [v: F-b6-docker]
