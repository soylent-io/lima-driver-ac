#!/bin/sh

# SPDX-License-Identifier: Apache-2.0

# host.lima.internal is the vmnet gateway, the Mac's address for an Apple container;
# Lima's 06-etc-hosts.sh writes its user-mode network address, which does not exist here.
set -eu
gw=$(ip -4 route show default | awk '{print $3; exit}')
[ -n "$gw" ] || exit 0
sed -i '/[[:space:]]host\.lima\.internal$/d' /etc/hosts
printf '%s\thost.lima.internal\n' "$gw" >>/etc/hosts
