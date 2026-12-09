#!/bin/sh

# SPDX-License-Identifier: Apache-2.0

# Replaces Lima's script of the same name, which waits up to a minute for NTP when the
# guest has no RTC: an Apple container has no RTC and systemd-timesyncd does not run in a
# container, but vminitd sets the guest clock from the host. Lima overwrites its own copy
# with this one without truncating, so this must exit before any leftover text.
exit 0
