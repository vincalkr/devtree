#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p bin
echo "== Compilazione standalone (Go + Fyne) =="
go build -trimpath -ldflags="-s -w" -o bin/devtree .
strip bin/devtree 2>/dev/null || true
echo "== Creato: bin/devtree =="
ls -lh bin/devtree
ldd bin/devtree
