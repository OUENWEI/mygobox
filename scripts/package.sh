#!/usr/bin/env bash
# Build reproducible source/data archives without relying on git.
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
(
  cd "$ROOT/mygobox-testkit"
  CGO_ENABLED=0 GOTOOLCHAIN="${GOTOOLCHAIN:-local}" "$GO" build ./...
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
  --exclude='mygobox-testkit/' \
  --exclude='scripts/' \
  "$ROOT/" "$STAGE/core/mygobox/"

echo "==> stage testkit (separate companion archive)"
mkdir -p "$STAGE/companion/mygobox/mygobox-testkit"
rsync -a \
  --exclude='.gocache/' \
  --exclude='.gomodcache/' \
  --exclude='.dockerconfig/' \
  --exclude='benchmark/compare/bin/' \
  --exclude='benchmark/compare/src/' \
  --exclude='benchmark/compare/buildlogs/' \
  --exclude='benchmark/compare/__pycache__/' \
  --exclude='**/__pycache__/' \
  "$ROOT/mygobox-testkit/" "$STAGE/companion/mygobox/mygobox-testkit/"

mkdir -p "$DIST"
rm -f "$DIST"/*.tar.gz "$DIST"/SHA256SUMS
EPOCH="${SOURCE_DATE_EPOCH:-$(date +%s)}"

echo "==> archive core"
tar --sort=name --mtime="@$EPOCH" --owner=0 --group=0 --numeric-owner \
  -C "$STAGE/core" -czf "$DIST/mygobox-v${VERSION}-src.tar.gz" mygobox

echo "==> archive testkit data"
tar --sort=name --mtime="@$EPOCH" --owner=0 --group=0 --numeric-owner \
  -C "$STAGE/companion" -czf "$DIST/mygobox-testkit-v${VERSION}-data.tar.gz" \
  mygobox/mygobox-testkit

echo "==> checksums"
(
  cd "$DIST"
  sha256sum \
    "mygobox-v${VERSION}-src.tar.gz" \
    "mygobox-testkit-v${VERSION}-data.tar.gz" > SHA256SUMS
  cat SHA256SUMS
)

echo "==> done: $DIST"
