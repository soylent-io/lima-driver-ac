## 1. Code and templates (lima-driver-ac)

- [ ] 1.1 Driver: `SkipSocketForwarding` off (T2)
- [ ] 1.2 `templates/ac-docker.yaml`, `ac-docker-rootful.yaml` on Lima's templates (T1); `ac-containerd.yaml`
- [ ] 1.3 `docs/ac.md`: Docker, containerd, published ports and the kernel (T3)

## 2. Checks (Intel Mac)

- [ ] 2.1 `make test lint`
- [ ] 2.2 Rootful: READY; from the Mac through `<instance>/sock/docker.sock`: `docker run --rm hello-world`, `docker run -d -p 8094:80 nginx` answers on `127.0.0.1:8094`, `docker build`
- [ ] 2.3 Rootless: READY; `docker run --rm hello-world` through the forwarded socket
- [ ] 2.4 containerd: `nerdctl run --rm hello-world` in the guest
