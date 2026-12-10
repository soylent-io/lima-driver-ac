## 1. Reports (lima-vm/lima)

- [x] 1.1 lima#3788 comment: release, Q6 questions (https://github.com/lima-vm/lima/issues/3788#issuecomment-7582972022)
- [x] 1.2 lima#5883 comment: nil `conn` from `GuestAgentConn` (https://github.com/lima-vm/lima/issues/5883#issuecomment-7582971253)
- [x] 1.3 lima#5992: `CONFIG_INET_DIAG` (https://github.com/lima-vm/lima/issues/5992)

## 2. Pull requests (lima-vm/lima), from soylent-io/lima

Each branch went through `/simplify` and `/code-review --fix` until a round found nothing new;
Go tests and golangci-lint pass (Linux tests on the build host).

- [x] 2.1 `cidata-driver-boot-script-override`: a driver boot script replaces Lima's of the same path (F-b0-ntp)
- [x] 2.2 `guestagent-sock-diag-warning`: warn once when sock_diag fails (lima#5992, the maintainer's option 1)
- [x] 2.2b `guestagent-proc-net-fallback` (stacked on 2.2): `/proc/net` fallback; not submitted, the maintainer declined the parser
- [x] 2.3 `external-server-nil-ga-conn`: no `ga.sock` proxy for a nil conn (lima#5883)
- [x] 2.4 Draft PRs opened: lima#5993 (2.1), lima#5994 (2.3), lima#5995 (2.2)
- [x] 2.4b DCO sign-off (the user's, at their request), PRs marked ready
- [x] 2.5 lima#5992 comment: `ac` ships a guest kernel with `CONFIG_INET_DIAG` (https://github.com/lima-vm/lima/issues/5992#issuecomment-7585627545)
- [x] 2.6 soylent-io/container: default kernel with `CONFIG_INET_DIAG` (containerization fork's kernel), handed to the container session; superseded by [`ac-kernel`](../ac-kernel/): the driver boots its own kernel, soylent-io/container stays on Kata's

## 3. Follow-up

- [ ] 3.1 Q6 answered on lima#3788; listing in Lima's docs or in-tree plan
- [ ] 3.2 Lima's answers on #5883 and #5992 reflected in the driver (drop the `"unix"` workaround, kernel docs)
