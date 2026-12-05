#!/bin/sh
# Run from the checkout being packaged, with tags fetched from origin.
set -eu

tag=${1:?release tag required}
target=${2:?build commit required}
version=$(sed -n 's/^VERSION ?= //p' Makefile)
if [ "$tag" != "v$version" ] || [ ! -s "docs/releases/$tag.md" ]; then
    echo "Release tag must match Makefile VERSION and have release notes." >&2
    exit 1
fi
if ! tag_sha=$(git rev-parse --verify "refs/tags/$tag^{commit}" 2>/dev/null); then
    echo "Release tag $tag must already exist; create it at the intended commit first." >&2
    exit 1
fi
build_sha=$(git rev-parse --verify "$target^{commit}")
if [ "$tag_sha" != "$build_sha" ]; then
    echo "Release tag $tag points to $tag_sha, but the build is from $build_sha." >&2
    exit 1
fi
