#!/bin/bash
# Builds the Lima-ready images under images/ for linux/amd64 and linux/arm64 with Buildah,
# one multi-arch OCI archive per image in dist/images/<dir>.tar, tagged
# lima-driver-ac/<distro>:<version>. Runs on a Linux host with Buildah and qemu-user-binfmt.
# Usage: hack/build-images.sh [<dir> ...]   (default: every images/*/Dockerfile)
set -euo pipefail
cd "$(dirname "$0")/.."

: "${PLATFORMS:=linux/amd64 linux/arm64}"
: "${BUILDAH_ROOT:=$HOME/.cache/lima-driver-ac/buildah/storage}"
: "${BUILDAH_RUNROOT:=${XDG_RUNTIME_DIR:-/tmp}/lima-driver-ac-buildah}"
buildah() { command buildah --root "$BUILDAH_ROOT" --runroot "$BUILDAH_RUNROOT" "$@"; }

dirs=("$@")
if [ ${#dirs[@]} -eq 0 ]; then
	for d in images/*/Dockerfile; do dirs+=("$(basename "$(dirname "$d")")"); done
fi

mkdir -p dist/images
for dir in "${dirs[@]}"; do
	distro=${dir%%-*} version=${dir#*-}
	name=lima-driver-ac/$distro:$version
	echo "== $name"
	buildah manifest rm "$name" >/dev/null 2>&1 || true
	buildah manifest create "$name" >/dev/null
	for p in $PLATFORMS; do
		buildah build --pull --platform "$p" --manifest "$name" \
			--label org.opencontainers.image.source=https://github.com/soylent-io/lima-driver-ac \
			--label "org.opencontainers.image.description=Lima-ready $distro $version for vmType: ac" \
			-f "images/$dir/Dockerfile" "images/$dir"
	done
	rm -f "dist/images/$dir.tar"
	buildah manifest push --all "$name" "oci-archive:dist/images/$dir.tar:$name"
done
