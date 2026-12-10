#!/bin/bash
# Runs Lima's hack/test-templates.sh (from a Lima checkout of the version in go.mod) against
# the ac templates, with the driver from _output/<arch> (make build first).
#   AC_KERNEL   guest kernel with CONFIG_INET_DIAG, when container's default kernel lacks it
#               (the port forwarding checks need it)
#   LIMA_SRC    Lima checkout (default: .cache/lima-src, cloned at the go.mod version)
#   LIMA_HOME   default ~/.lima-ac-test, so that instance names do not clash
#   AC_KEEP     non-empty: do not delete the instances
# Usage: hack/test-templates.sh [<template> ...]   (default: ac-containerd ac-docker ac-alpine-3.24)
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD

if [ -n "${AC_KERNEL:-}" ]; then
	AC_KERNEL=$(cd "$(dirname "$AC_KERNEL")" && pwd)/$(basename "$AC_KERNEL")
fi
lima_version=$(go list -m -f '{{.Version}}' github.com/lima-vm/lima/v2)
: "${LIMA_SRC:=$root/.cache/lima-src}"
if [ ! -d "$LIMA_SRC" ]; then
	git clone -q --depth 1 --branch "$lima_version" https://github.com/lima-vm/lima.git "$LIMA_SRC"
fi
# Lima's script takes the first macOS interface with an address as the host's LAN IP; one
# without a link (e.g. Thunderbolt Bridge) is not reachable. Use the default route's.
# shellcheck disable=SC2016
sed -i.orig 's#^\([[:space:]]*hostip=\)$(system_profiler SPNetworkDataType.*#\1$(ipconfig getifaddr "$(route -n get default | awk '"'"'/interface:/{print $2}'"'"')")#' \
	"$LIMA_SRC/hack/test-templates.sh"
lima_test=$LIMA_SRC/hack/test-templates.sh
# AC_KEEP=1 keeps the instances (failed ones for debugging); delete them before rerunning.
if [ -n "${AC_KEEP:-}" ]; then
	# shellcheck disable=SC2016
	sed 's#^defer "limactl delete -f \\"\$NAME\\""$#: keep#' "$lima_test" >"$LIMA_SRC/hack/test-templates-keep.sh"
	chmod +x "$LIMA_SRC/hack/test-templates-keep.sh"
	lima_test=$LIMA_SRC/hack/test-templates-keep.sh
fi
export LIMA_HOME=${LIMA_HOME:-$HOME/.lima-ac-test}
LIMA_DRIVERS_PATH=$root/_output/$(go env GOARCH)
export LIMA_DRIVERS_PATH

templates=("$@")
[ ${#templates[@]} -gt 0 ] || templates=(ac-containerd ac-docker ac-alpine-3.24)

# Lima's script picks its checks from the file name: "docker" uses the Docker engine,
# "alpine*" skips systemd and the container engine, others use nerdctl.
test_name() {
	case "$1" in
	ac-docker) echo docker ;;
	ac-alpine-*) echo "alpine-${1#ac-alpine-}" ;;
	*) echo "$1" ;;
	esac
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failed=()
for t in "${templates[@]}"; do
	name=$(test_name "$t")
	file=$work/$name.yaml
	{
		printf 'base: %s\n' "$root/templates/$t.yaml"
		[ -z "${AC_KERNEL:-}" ] || printf 'vmOpts:\n  ac:\n    kernel: %s\n' "$AC_KERNEL"
	} | limactl tmpl copy --embed - "$file"
	echo "=== $t (as $name)"
	if ! "$lima_test" "$file"; then
		failed+=("$t")
	fi
done
if [ ${#failed[@]} -gt 0 ]; then
	echo "FAILED: ${failed[*]}" >&2
	exit 1
fi
echo "PASSED: ${templates[*]}"
