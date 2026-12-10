#!/bin/sh

# SPDX-License-Identifier: Apache-2.0

# For an Apple container the Mac is the vmnet gateway, not Lima's user-mode host address
# (192.168.5.2). Runs after Lima's 06-etc-hosts.sh (host.lima.internal) and
# 07-etc-environment.sh (localhost in proxy variables).
set -eu
gw=$(ip -4 route show default | awk '{print $3; exit}')
[ -n "$gw" ] || exit 0
sed -i '/[[:space:]]host\.lima\.internal$/d' /etc/hosts
printf '%s\thost.lima.internal\n' "$gw" >>/etc/hosts
[ ! -f /etc/environment ] || sed -i -E "s#://192\.168\.5\.2([:/\"]|$)#://${gw}\1#g" /etc/environment
