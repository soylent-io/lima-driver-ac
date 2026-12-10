## 1. Reports (lima-vm/lima)

- [x] 1.1 lima#3788 comment: release, Q6 questions (https://github.com/lima-vm/lima/issues/3788#issuecomment-7582972022)
- [x] 1.2 lima#5883 comment: nil `conn` from `GuestAgentConn` (https://github.com/lima-vm/lima/issues/5883#issuecomment-7582971253)
- [x] 1.3 lima#5992: `CONFIG_INET_DIAG` (https://github.com/lima-vm/lima/issues/5992)

## 2. Pull requests (lima-vm/lima), from soylent-io/lima

Each branch went through `/simplify` and `/code-review --fix` until a round found nothing new;
Go tests and golangci-lint pass (Linux tests on the build host).

- [x] 2.1 `cidata-driver-boot-script-override`: a driver boot script replaces Lima's of the same path (F-b0-ntp)
- [x] 2.2 `guestagent-proc-net-fallback`: `/proc/net` when sock_diag fails (lima#5992)
- [x] 2.3 `external-server-nil-ga-conn`: no `ga.sock` proxy for a nil conn (lima#5883)
- [ ] 2.4 Human review, DCO sign-off and PR text by the submitter, PRs opened (Lima's AI contribution rules)
- [ ] 2.5 Intel Mac: the `/proc/net` fallback forwards a port with `container`'s default kernel (lima-guestagent from 2.2)

## 3. Follow-up

- [ ] 3.1 Q6 answered on lima#3788; listing in Lima's docs or in-tree plan
- [ ] 3.2 Lima's answers on #5883 and #5992 reflected in the driver (drop the `"unix"` workaround, kernel docs)
