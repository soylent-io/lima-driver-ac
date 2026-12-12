## 1. Kernel build and release (lima-driver-ac)

- [x] 1.1 `kernel/` copied from soylent-io/containerization `intel-host` (bf03b40, Linux 6.18.67), output to `_output/kernel/`
- [x] 1.2 `.github/workflows/kernel.yml`: tag check, build per arch on ubuntu-24.04-arm, package, release with `--latest=false`
- [x] 1.3 Tag `kernel-6.18.67-ac.1`; workflow passes (both arches in parallel, about 11 min); release has both archives and `.sha256`, not latest
- [x] 1.4 Intel Mac: the x86_64 archive's digest checks; `vmOpts.ac.kernel` with `vmlinuz-6.18.67-ac.1` boots (`uname -r` 6.18.67-ac.1) and a guest listener on 8092 answers at 127.0.0.1:8092; docs/ac.md points at the release

## 2. The driver boots its own kernel

- [x] 2.1 `kernel.go`: release and per-arch digests pinned; downloaded with Lima's downloader (digest checked), extracted with macOS tar, kept in `~/Library/Caches/lima-driver-ac/kernel/<release>/`; `vmOpts.ac.kernel` unset uses it, `container` keeps container's default
- [x] 2.2 Intel Mac: `template:ac` with no kernel option downloads it once, boots `6.18.67-ac.1`, forwards a guest port to 127.0.0.1 [v: 2026-12-10]
- [x] 2.3 Docs and templates: no `container system kernel set` step

## 3. Forks (the container session, the user's choice)

- [x] 3.1 soylent-io/container stays on Kata's kernel (1.7.1-multiarch.4); soylent-io/containerization's kernel jobs removed, its releases kept
