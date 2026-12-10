## Why

Block B9 of `openspec/reference/ac-driver/README.md`: tell Lima about the driver (lima#3788),
settle name and home (Q6), and report what the driver had to work around in Lima.

## What Changes

Upstream (lima-vm/lima), nothing in this repository's code:

- lima#3788: comment with the v0.1.0 release, Q6 (name, listing in docs or in tree).
- lima#5883: comment on the nil-connection case of `GuestAgentConn` (F-b0-ga-sock), which
  PR #5948 would make worse.
- lima#5992: no ports forwarded, silently, without `CONFIG_INET_DIAG` (F-b0-inet-diag).
- A PR for same-name driver boot scripts (F-b0-ntp): branch
  `soylent-io/lima:cidata-driver-boot-script-override`, opened by a human (Lima's AI rules:
  only the submitter signs off the DCO and writes the PR text).
- Not reported: `FillConfig` (the driver's own bug, F-b8-configure).

## Impact

- lima-vm/lima issues and PRs; findings and the README's Q6 row here.
