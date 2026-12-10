#!/bin/sh

# SPDX-License-Identifier: Apache-2.0

# Lima replaces localhost in proxy variables with its user-mode network's host address
# (192.168.5.2); for an Apple container the Mac is the vmnet gateway. Runs after Lima's
# 07-etc-environment.sh.
set -eu
gw=$(ip -4 route show default | awk '{print $3; exit}')
[ -n "$gw" ] || exit 0
[ -f /etc/environment ] || exit 0
sed -i "s#://192\.168\.5\.2\([:/\"]\)#://${gw}\1#g" /etc/environment
