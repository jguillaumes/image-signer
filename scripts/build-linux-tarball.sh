#!/usr/bin/env bash
set -euo pipefail

die() {
  printf 'Error: %s\n' "$*" >&2
  exit 1
}

if [[ $# -gt 1 ]]; then
  die "Usage: $0 [version]"
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

[[ "$(uname -s)" == "Linux" ]] || die "This script must run on Linux."
[[ "$(uname -m)" == "x86_64" ]] || die "This script builds an amd64 package and requires x86_64 Linux."

if [[ $# -eq 1 ]]; then
  VERSION="$1"
else
  VERSION="$(git describe --tags --exact-match HEAD 2>/dev/null || true)"
  [[ -n "$VERSION" ]] || die "HEAD is not tagged; pass a version, for example: $0 1.0.0"
fi
VERSION="${VERSION#v}"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$ ]] ||
  die "Version must be semantic, for example 1.0.0 or 1.0.0-rc.1."

for tool in go pkg-config cc c++ tar; do
  command -v "$tool" >/dev/null 2>&1 || die "Required tool not found: $tool"
done

pkg-config --exists Qt6Widgets || die "Qt Widgets development files are not available through pkg-config."
pkg-config --exists cfitsio || die "CFITSIO development files are not available through pkg-config."

mkdir -p "$ROOT/build"
BUILD_ROOT="$(mktemp -d "$ROOT/build/image-signer-linux-amd64.XXXXXX")"
trap 'rm -rf "$BUILD_ROOT"' EXIT
STAGING="$BUILD_ROOT/image-signer-linux-amd64"
DIST="$ROOT/dist"
ARCHIVE="$DIST/ImageSigner-${VERSION}-linux-amd64.tar.gz"

mkdir -p "$STAGING" "$DIST"
(cd "$ROOT/go" && go build -buildvcs=false -o "$STAGING/image-signer" ./cmd/image-signer)
cp "$ROOT/LICENSE" "$STAGING/LICENSE"
cp "$ROOT/go/packaging/linux/README.txt" "$STAGING/README.txt"
tar -C "$BUILD_ROOT" -czf "$ARCHIVE" image-signer-linux-amd64

printf 'Created Linux amd64 package: %s\n' "$ARCHIVE"
