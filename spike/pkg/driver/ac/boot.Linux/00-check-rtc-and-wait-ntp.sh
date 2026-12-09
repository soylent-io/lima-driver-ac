#!/bin/sh

# SPDX-License-Identifier: Apache-2.0

# Replaces Lima's script of the same name: an Apple container has no RTC and
# systemd-timesyncd does not run in a container, but vminitd sets the guest
# clock from the host, so there is nothing to wait for.
exit 0
