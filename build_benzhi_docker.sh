#!/usr/bin/env sh
set -eu
platform="${1:-linux/arm64}"
tag="${2:-beaconline-publish-control:local}"
docker buildx build --platform "$platform" --load -f benzhi.Dockerfile -t "$tag" .
