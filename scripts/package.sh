#!/usr/bin/env bash
# Build reproducible core source archives without relying on git.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="$(tr -d '[:space:]' < "$ROOT/VERSION")"
GO="${GO:-go}"
DIST="$ROOT/dist"
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
export GOCACHE="$STAGE/gocache"
mkdir -p "$GOCACHE"

if [[ -z "$VERSION" ]]; then
  echo "VERSION is empty" >&2
  exit 1
fi

echo "==> build checks"
(
  cd "$ROOT"
  CGO_ENABLED=0 GOTOOLCHAIN="${GOTOOLCHAIN:-local}" "$GO" build ./...
  CGO_ENABLED=0 GOTOOLCHAIN="${GOTOOLCHAIN:-local}" "$GO" vet ./...
)
echo "==> stage core"
mkdir -p "$STAGE/core/mygobox"
rsync -a \
  --exclude='.git/' \
  --exclude='.gocache/' \
  --exclude='.gomodcache/' \
  --exclude='.dockerconfig/' \
  --exclude='.idea/' \
  --exclude='.probe/' \
  --exclude='.package-cache/' \
  --exclude='bridge/' \
  --exclude='dist/' \
  --exclude='scripts/' \
  "$ROOT/" "$STAGE/core/mygobox/"

mkdir -p "$DIST"
rm -f "$DIST"/*.tar.gz "$DIST"/SHA256SUMS
EPOCH="${SOURCE_DATE_EPOCH:-$(date +%s)}"

echo "==> archive core"
tar --sort=name --mtime="@$EPOCH" --owner=0 --group=0 --numeric-owner \
  -C "$STAGE/core" -czf "$DIST/mygobox-v${VERSION}-src.tar.gz" mygobox

echo "==> checksums"
(
  cd "$DIST"
  sha256sum "mygobox-v${VERSION}-src.tar.gz" > SHA256SUMS
  cat SHA256SUMS
)

echo "==> done: $DIST"
