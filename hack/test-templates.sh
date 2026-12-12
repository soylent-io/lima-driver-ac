#!/bin/bash
# Runs Lima's hack/test-templates.sh (from a Lima checkout of the version in go.mod) against
# the ac templates, with the driver from _output/<arch> (make build first).
#   AC_KERNEL   another guest kernel than the driver's own, or "container" for container's
#               default (it needs CONFIG_INET_DIAG for the port forwarding checks)
#   LIMA_SRC    Lima checkout (default: .cache/lima-src, cloned at the go.mod version)
#   LIMA_HOME   default ~/.lima-ac-test, so that instance names do not clash
#   AC_KEEP     non-empty: keep the instances (for debugging; delete them before rerunning)
# Usage: hack/test-templates.sh [<template> ...]   (default: ac-containerd ac-docker ac-alpine-3.24)
set -euo pipefail
# Relative to the caller's directory.
if [ -n "${AC_KERNEL:-}" ] && [ "$AC_KERNEL" != container ]; then
	AC_KERNEL=$(cd "$(dirname "$AC_KERNEL")" && pwd)/$(basename "$AC_KERNEL")
fi
if [ -n "${LIMA_SRC:-}" ]; then
	case "$LIMA_SRC" in /*) ;; *) LIMA_SRC=$PWD/$LIMA_SRC ;; esac
fi
cd "$(dirname "$0")/.."
root=$PWD

lima_version=$(go list -m -f '{{.Version}}' github.com/lima-vm/lima/v2)
: "${LIMA_SRC:=$root/.cache/lima-src}"
if [ ! -d "$LIMA_SRC" ]; then
	git clone -q --depth 1 --branch "$lima_version" https://github.com/lima-vm/lima.git "$LIMA_SRC"
elif [ "$(git -C "$LIMA_SRC" describe --tags --exact-match 2>/dev/null)" != "$lima_version" ]; then
	echo "hack/test-templates.sh: $LIMA_SRC is not Lima $lima_version (go.mod); remove it to re-clone" >&2
	exit 1
fi
# A patched copy of Lima's script, next to it (it sources hack/common.inc.sh):
# - Lima takes the first macOS interface with an address as the host's LAN IP; one without a
#   link (e.g. Thunderbolt Bridge) is not reachable. Use the default route's interface.
# - AC_KEEP: drop the deferred `limactl delete`.
lima_test=$LIMA_SRC/hack/test-templates-ac.sh
# shellcheck disable=SC2016
hostip='s#^\([[:space:]]*hostip=\)$(system_profiler SPNetworkDataType.*#\1$(ipconfig getifaddr "$(route -n get default | awk '"'"'/interface:/{print $2}'"'"')")#'
# shellcheck disable=SC2016
keep='s#^defer "limactl delete -f \\"\$NAME\\""$#: keep#'
sed -e "$hostip" ${AC_KEEP:+-e "$keep"} "$LIMA_SRC/hack/test-templates.sh" >"$lima_test"
chmod +x "$lima_test"
grep -q 'ipconfig getifaddr' "$lima_test" || { echo "hack/test-templates.sh: hostip patch did not apply" >&2; exit 1; }
if [ -n "${AC_KEEP:-}" ] && ! grep -q '^: keep$' "$lima_test"; then
	echo "hack/test-templates.sh: AC_KEEP patch did not apply" >&2
	exit 1
fi
export LIMA_HOME=${LIMA_HOME:-$HOME/.lima-ac-test}
LIMA_DRIVERS_PATH=$root/_output/${ARCH:-$(go env GOARCH)}
export LIMA_DRIVERS_PATH

templates=("$@")
[ ${#templates[@]} -gt 0 ] || templates=(ac-containerd ac-docker ac-alpine-3.24)

# Lima's script picks its checks from the file name: "docker" uses the Docker engine,
# "alpine*" skips systemd and the container engine, others use nerdctl.
test_name() {
	case "$1" in
	ac-docker | ac-docker-rootful) echo docker ;;
	ac-alpine-*) echo "alpine-${1#ac-alpine-}" ;;
	*) echo "$1" ;;
	esac
}

if [ -n "${AC_KEEP:-}" ]; then
	names=$(for t in "${templates[@]}"; do test_name "$t"; done | sort | uniq -d)
	if [ -n "$names" ]; then
		echo "hack/test-templates.sh: AC_KEEP: more than one template runs as instance $names" >&2
		exit 1
	fi
fi

q="'" # AC_KERNEL in a single-quoted YAML scalar
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# Lima's script needs GNU timeout ("3m"); MacPorts' timeout port reads "3m" as 3 seconds.
if ! timeout --version 2>/dev/null | grep -q GNU; then
	gnu_timeout=$(command -v gtimeout) || {
		echo "hack/test-templates.sh: needs GNU timeout (coreutils)" >&2
		exit 1
	}
	mkdir "$work/bin"
	ln -s "$gnu_timeout" "$work/bin/timeout"
	PATH=$work/bin:$PATH
fi

failed=()
for t in "${templates[@]}"; do
	name=$(test_name "$t")
	file=$work/$name.yaml
	{
		printf 'base: %s\n' "$root/templates/$t.yaml"
		[ -z "${AC_KERNEL:-}" ] || printf "vmOpts:\n  ac:\n    kernel: '%s'\n" "${AC_KERNEL//$q/$q$q}"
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
