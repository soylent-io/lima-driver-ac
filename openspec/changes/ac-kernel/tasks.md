## 1. Kernel build and release (lima-driver-ac)

- [x] 1.1 `kernel/` copied from soylent-io/containerization `intel-host` (bf03b40, Linux 6.18.67), output to `_output/kernel/`
- [x] 1.2 `.github/workflows/kernel.yml`: tag check, build per arch on ubuntu-24.04-arm, package, release with `--latest=false`
- [ ] 1.3 Tag `kernel-6.18.67-ac.1`; workflow passes; release has both archives and `.sha256`
- [ ] 1.4 Intel Mac: `container system kernel set --tar <release url> --digest … --binary vmlinuz-6.18.67-ac.1` and an `ac` instance forwards a guest port; docs/ac.md points at the release

## 2. Forks (handed to the container session)

- [ ] 2.1 soylent-io/container: default kernel URL at this repository's release (or keep containerization's)
- [ ] 2.2 soylent-io/containerization: drop its kernel release jobs once 2.1 is done
