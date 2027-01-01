#!/usr/bin/env bash
# Fail when a local image has a high or critical vulnerability that already has a fix (ADR-0050).
#   scripts/ci/scan_image.sh <image>
# The scanner gets a copy of the image as a file: never the Docker socket or registry credentials.
set -euo pipefail

# grype v0.124.0, pinned by digest.
GRYPE="ghcr.io/anchore/grype@sha256:4a04a5aa499cf7b31034a7a64adc098d642ab35b76535db878503dfacf8e9a77"

image="${1:?usage: scan_image.sh <image>}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
docker save "$image" -o "$work/image.tar"
chmod 755 "$work"
chmod 644 "$work/image.tar"
docker run --rm -v "$work/image.tar:/image.tar:ro" "$GRYPE" docker-archive:/image.tar --only-fixed --fail-on high
