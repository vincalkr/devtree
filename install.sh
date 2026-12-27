#!/usr/bin/env bash
# Install DevTree: compiled binary, .desktop launcher and application icon.
#   ./install.sh          system-wide (/usr/local, /usr/share) — requires root
#   ./install.sh --user   current user only (~/.local)
set -euo pipefail
cd "$(dirname "$(realpath "$0")")"

USER_MODE=0
for arg in "$@"; do
  case "$arg" in
    --user) USER_MODE=1 ;;
    -h|--help) echo "Usage: ./install.sh [--user]"; exit 0 ;;
    *) echo "Opzione sconosciuta: $arg" >&2; exit 1 ;;
  esac
done

if (( USER_MODE )); then
  BIN_DIR="$HOME/.local/bin"
  APP_DIR="$HOME/.local/share/applications"
  ICON_DIR="$HOME/.local/share/icons"
else
  if (( EUID != 0 )); then
    exec sudo -p "Password per installare DevTree nel sistema: " "$0" "$@"
  fi
  BIN_DIR="/usr/local/bin"
  APP_DIR="/usr/share/applications"
  ICON_DIR="/usr/share/icons"
fi

if command -v desktop-file-validate >/dev/null 2>&1; then
  desktop-file-validate devtree.desktop
fi

echo "== Compilazione =="
./build.sh

echo "== Installazione in $BIN_DIR, $APP_DIR, $ICON_DIR =="
install -d -m 755 "$BIN_DIR" "$APP_DIR"
install -m 755 bin/devtree "$BIN_DIR/devtree"
install -m 644 devtree.desktop "$APP_DIR/devtree.desktop"

for size in 48x48 64x64 128x128 256x256; do
  install -d -m 755 "$ICON_DIR/hicolor/$size/apps"
  install -m 644 "assets/hicolor/$size/apps/devtree.png" "$ICON_DIR/hicolor/$size/apps/devtree.png"
done
install -d -m 755 "$ICON_DIR/hicolor/scalable/apps"
install -m 644 assets/hicolor/scalable/apps/devtree.svg "$ICON_DIR/hicolor/scalable/apps/devtree.svg"

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$APP_DIR"
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -f -t "$ICON_DIR/hicolor" || echo "Nota: aggiornamento cache icone non riuscito (icone comunque installate)"
fi

echo "== Installato: $BIN_DIR/devtree =="
if (( USER_MODE )) && [[ ":$PATH:" != *":$BIN_DIR:"* ]]; then
  echo "Nota: aggiungi $BIN_DIR al PATH per avviare 'devtree' dal terminale."
fi
