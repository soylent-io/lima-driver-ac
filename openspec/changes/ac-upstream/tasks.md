## 1. Reports (lima-vm/lima)

- [x] 1.1 lima#3788 comment: release, Q6 questions (https://github.com/lima-vm/lima/issues/3788#issuecomment-7582972022)
- [x] 1.2 lima#5883 comment: nil `conn` from `GuestAgentConn` (https://github.com/lima-vm/lima/issues/5883#issuecomment-7582971253)
- [x] 1.3 lima#5992: `CONFIG_INET_DIAG` (https://github.com/lima-vm/lima/issues/5992)

## 2. Pull request (lima-vm/lima)

- [x] 2.1 Branch `soylent-io/lima:cidata-driver-boot-script-override`: a driver boot script replaces Lima's of the same path; unit test; `go test ./pkg/cidata`, golangci-lint clean
- [ ] 2.2 Human review, `git commit --amend -s`, PR text by the submitter, PR opened

## 3. Follow-up

- [ ] 3.1 Q6 answered on lima#3788; listing in Lima's docs or in-tree plan
- [ ] 3.2 Lima's answers on #5883 and #5992 reflected in the driver (drop the `"unix"` workaround, kernel docs)
