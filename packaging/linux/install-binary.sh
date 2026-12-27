#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
INSTALL_DIR="${INSTALL_DIR:-${XDG_BIN_HOME:-$HOME/.local/bin}}"
DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"

mkdir -p "$INSTALL_DIR" "$DATA_HOME/icons/hicolor/256x256/apps" "$DATA_HOME/applications"
install -m 0755 "$ROOT_DIR/umajpvpn" "$INSTALL_DIR/umajpvpn"
install -m 0644 "$ROOT_DIR/packaging/linux/umajpvpn.png" "$DATA_HOME/icons/hicolor/256x256/apps/umajpvpn.png"
sed "s|^Exec=AppRun$|Exec=\"$INSTALL_DIR/umajpvpn\"|" "$ROOT_DIR/packaging/linux/umajpvpn.desktop" > "$DATA_HOME/applications/umajpvpn.desktop"

printf 'UmaJPVPN installed to %s/umajpvpn\n' "$INSTALL_DIR"
printf 'Desktop launcher and icon installed. Run: umajpvpn\n'
case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) printf 'Add %s to PATH if it is not already present.\n' "$INSTALL_DIR" ;;
esac
