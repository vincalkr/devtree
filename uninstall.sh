#!/usr/bin/env bash
# Remove DevTree installed by ./install.sh (binary, launcher and icon).
# Preferences in ~/.config/fyne/devtree.device.map are kept.
#   ./uninstall.sh          system-wide removal — requires root
#   ./uninstall.sh --user   current-user removal
set -euo pipefail

USER_MODE=0
for arg in "$@"; do
  case "$arg" in
    --user) USER_MODE=1 ;;
    -h|--help) echo "Usage: ./uninstall.sh [--user]"; exit 0 ;;
    *) echo "Opzione sconosciuta: $arg" >&2; exit 1 ;;
  esac
done

if (( USER_MODE )); then
  BIN_DIR="$HOME/.local/bin"
  APP_DIR="$HOME/.local/share/applications"
  ICON_DIR="$HOME/.local/share/icons"
else
  if (( EUID != 0 )); then
    exec sudo -p "Password per rimuovere DevTree dal sistema: " "$0" "$@"
  fi
  BIN_DIR="/usr/local/bin"
  APP_DIR="/usr/share/applications"
  ICON_DIR="/usr/share/icons"
fi

echo "== Rimozione da $BIN_DIR, $APP_DIR, $ICON_DIR =="
rm -f "$BIN_DIR/devtree" "$APP_DIR/devtree.desktop"

for size in 48x48 64x64 128x128 256x256; do
  rm -f "$ICON_DIR/hicolor/$size/apps/devtree.png"
  rmdir "$ICON_DIR/hicolor/$size/apps" "$ICON_DIR/hicolor/$size" 2>/dev/null || true
done
rm -f "$ICON_DIR/hicolor/scalable/apps/devtree.svg"
rmdir "$ICON_DIR/hicolor/scalable/apps" "$ICON_DIR/hicolor/scalable" 2>/dev/null || true

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$APP_DIR"
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -f -t "$ICON_DIR/hicolor" || echo "Nota: aggiornamento cache icone non riuscito"
fi

echo "== Disinstallato (le preferenze utente sono state conservate) =="
