#!/bin/sh

# SPDX-License-Identifier: Apache-2.0

# container's kernels have no loadable modules (no /proc/modules) and the images no
# /lib/modules, so tools that look for a feature there, such as Docker's rootless setup
# checking for nf_tables, miss it although it is built in (F-b6-modules-builtin). List the
# built-in netfilter modules that /proc/config.gz reports in modules.builtin.
set -eu
[ -e /proc/modules ] && exit 0
[ -r /proc/config.gz ] || exit 0
dir=/lib/modules/$(uname -r)
mkdir -p "$dir"
touch "$dir/modules.builtin"
config=$(zcat /proc/config.gz)
while read -r option path; do
	if printf '%s\n' "$config" | grep -qx "CONFIG_$option=y" &&
		! grep -qx "$path" "$dir/modules.builtin"; then
		echo "$path" >>"$dir/modules.builtin"
	fi
done <<'LIST'
NF_TABLES kernel/net/netfilter/nf_tables.ko
IP_NF_IPTABLES kernel/net/ipv4/netfilter/ip_tables.ko
IP6_NF_IPTABLES kernel/net/ipv6/netfilter/ip6_tables.ko
NF_NAT kernel/net/netfilter/nf_nat.ko
NF_CONNTRACK kernel/net/netfilter/nf_conntrack.ko
BRIDGE kernel/net/bridge/bridge.ko
BRIDGE_NETFILTER kernel/net/bridge/br_netfilter.ko
OVERLAY_FS kernel/fs/overlayfs/overlay.ko
VETH kernel/drivers/net/veth.ko
LIST
