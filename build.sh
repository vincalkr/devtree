#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p bin

# --- Versioning ---------------------------------------------------------------
# Priority: exact git tag on HEAD, otherwise the VERSION file, otherwise
# "git describe" (commit hash). A "+dirty" marker is appended when the
# working tree has uncommitted changes.
VERSION="$(git describe --tags --exact-match 2>/dev/null || true)"
if [[ -z "$VERSION" && -f VERSION ]]; then
  VERSION="$(tr -d '[:space:]' < VERSION)"
fi
if [[ -z "$VERSION" ]]; then
  VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
fi
if [[ -z "$VERSION" ]]; then
  VERSION="dev"
elif [[ -n "$(git status --porcelain 2>/dev/null)" ]]; then
  VERSION="${VERSION}+dirty"
fi
COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
DATE="$(date -u +%Y-%m-%d)"
# ------------------------------------------------------------------------------

echo "== Standalone build (Go + Fyne) — version: $VERSION =="
go build -trimpath \
  -ldflags "-s -w \
    -X devtree/internal/version.Version=$VERSION \
    -X devtree/internal/version.Commit=$COMMIT \
    -X devtree/internal/version.Date=$DATE" \
  -o bin/devtree .
strip bin/devtree 2>/dev/null || true
echo "== Created: bin/devtree =="
./bin/devtree -version
ls -lh bin/devtree
ldd bin/devtree