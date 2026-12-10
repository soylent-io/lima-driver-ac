#!/bin/bash
# Pushes dist/images/<dir>.tar (from hack/build-images.sh) with every arch to
# $REGISTRY/<distro>:<version>. Needs `skopeo login` to the registry first.
# Usage: hack/publish-images.sh [<dir> ...]   (default: every archive in dist/images)
set -euo pipefail
cd "$(dirname "$0")/.."

: "${REGISTRY:=ghcr.io/soylent-io/lima-driver-ac}"

archives=()
if [ $# -eq 0 ]; then
	for a in dist/images/*.tar; do archives+=("$a"); done
else
	for d in "$@"; do archives+=("dist/images/$d.tar"); done
fi

for a in "${archives[@]}"; do
	dir=$(basename "$a" .tar)
	distro=${dir%%-*} version=${dir#*-}
	echo "== $REGISTRY/$distro:$version"
	skopeo copy --all "oci-archive:$a" "docker://$REGISTRY/$distro:$version"
done
