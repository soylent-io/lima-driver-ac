#!/bin/sh

# SPDX-License-Identifier: Apache-2.0

# The root disk is a sparse file on the Mac that only shrinks when the guest discards freed
# blocks; without discard it grows with every rewrite (F-b5-discard). Online discard on /.
set -eu
mount -o remount,discard / 2>/dev/null || true
command -v fstrim >/dev/null 2>&1 && fstrim / >/dev/null 2>&1 || true
