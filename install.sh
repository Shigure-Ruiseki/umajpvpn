#!/bin/sh
set -eu

REPOSITORY="Shigure-Ruiseki/umajpvpn"
API_BASE="https://api.github.com/repos/${REPOSITORY}"
VERSION=""
FORMAT_OVERRIDE=""

usage() {
  cat <<'USAGE'
Install the latest UmaJPVPN desktop release.

Usage:
  install.sh [--version VERSION] [--format FORMAT] [--help]

Examples:
  curl -fsSL https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.sh | sh
  curl -fsSL https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.sh | sh -s -- --version 1.2.3

Linux selects DEB, RPM or Arch packages from the detected package manager.
Unsupported Linux distributions fall back to a user-local AppImage install.
macOS installs the native PKG and requests administrator authorization.
USAGE
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)
      [ "$#" -ge 2 ] || { echo "error: --version requires a value" >&2; exit 2; }
      VERSION=${2#v}
      shift 2
      ;;
    --format)
      [ "$#" -ge 2 ] || { echo "error: --format requires a value" >&2; exit 2; }
      FORMAT_OVERRIDE=$2
      shift 2
      ;;
    --help|-h) usage; exit 0 ;;
    *) echo "error: unknown argument: $1" >&2; usage >&2; exit 2 ;;
  esac
done

OS=$(uname -s)
MACHINE=$(uname -m)
if [ "$OS" = "Darwin" ] && command -v sysctl >/dev/null 2>&1 && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" = "1" ]; then
  MACHINE=arm64
fi
case "$MACHINE" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "error: unsupported CPU architecture: $MACHINE" >&2; exit 1 ;;
esac

command -v curl >/dev/null 2>&1 || { echo "error: curl is required" >&2; exit 1; }
command -v python3 >/dev/null 2>&1 || { echo "error: python3 is required" >&2; exit 1; }
if [ "$OS" = "Darwin" ]; then
  command -v shasum >/dev/null 2>&1 || { echo "error: shasum is required" >&2; exit 1; }
  FORMAT=macos
elif [ "$OS" = "Linux" ]; then
  command -v sha256sum >/dev/null 2>&1 || { echo "error: sha256sum is required" >&2; exit 1; }
  if command -v pacman >/dev/null 2>&1; then FORMAT=archlinux
  elif command -v apt-get >/dev/null 2>&1; then FORMAT=deb
  elif command -v dnf >/dev/null 2>&1 || command -v zypper >/dev/null 2>&1 || command -v yum >/dev/null 2>&1; then FORMAT=rpm
  else FORMAT=appimage
  fi
else
  echo "error: unsupported operating system: $OS" >&2
  exit 1
fi

# The application passes an explicit format for package-managed installations.
# This prevents a machine with multiple package tools from selecting the wrong one.
if [ -n "$FORMAT_OVERRIDE" ]; then
  case "$OS:$FORMAT_OVERRIDE" in
    Linux:deb)
      command -v apt-get >/dev/null 2>&1 || { echo "error: apt-get is required for deb updates" >&2; exit 1; }
      FORMAT=deb
      ;;
    Linux:rpm)
      command -v dnf >/dev/null 2>&1 || command -v zypper >/dev/null 2>&1 || command -v yum >/dev/null 2>&1 || { echo "error: no supported RPM package manager found" >&2; exit 1; }
      FORMAT=rpm
      ;;
    Linux:archlinux)
      command -v pacman >/dev/null 2>&1 || { echo "error: pacman is required for Arch updates" >&2; exit 1; }
      FORMAT=archlinux
      ;;
    Darwin:macos) FORMAT=macos ;;
    *) echo "error: format $FORMAT_OVERRIDE is not supported on $OS" >&2; exit 2 ;;
  esac
fi

if [ -n "$VERSION" ]; then
  case "$VERSION" in *[!0-9A-Za-z.+-]*|'') echo "error: invalid version: $VERSION" >&2; exit 2 ;; esac
  RELEASE_URL="${API_BASE}/releases/tags/v${VERSION}"
else
  RELEASE_URL="${API_BASE}/releases/latest"
fi
release_json=$(curl -fsSL --retry 3 -H 'Accept: application/vnd.github+json' "$RELEASE_URL")
TAG=$(printf '%s' "$release_json" | python3 -c 'import json,sys; print(json.load(sys.stdin)["tag_name"])')
VERSION=${TAG#v}
case "$FORMAT" in
  macos) ASSET="umajpvpn-${TAG}-macos-${ARCH}.pkg" ;;
  archlinux) ASSET="umajpvpn-${TAG}-linux-${ARCH}.pkg.tar.zst" ;;
  deb) ASSET="umajpvpn-${TAG}-linux-${ARCH}.deb" ;;
  rpm) ASSET="umajpvpn-${TAG}-linux-${ARCH}.rpm" ;;
  appimage) ASSET="umajpvpn-${TAG}-linux-${ARCH}.AppImage" ;;
esac
ASSET_URL=$(printf '%s' "$release_json" | python3 -c 'import json,sys; d=json.load(sys.stdin); n=sys.argv[1]; print(next((a["browser_download_url"] for a in d["assets"] if a["name"]==n), ""))' "$ASSET")
[ -n "$ASSET_URL" ] || { echo "error: release $TAG does not contain $ASSET" >&2; exit 1; }

TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT HUP INT TERM
curl -fsSL --retry 3 "$ASSET_URL" -o "$TMP_DIR/$ASSET"
curl -fsSL --retry 3 "https://github.com/${REPOSITORY}/releases/download/${TAG}/SHA256SUMS.txt" -o "$TMP_DIR/SHA256SUMS.txt"
EXPECTED=$(awk -v name="$ASSET" '$2 == name || $2 == "*" name { print $1; exit }' "$TMP_DIR/SHA256SUMS.txt")
[ -n "$EXPECTED" ] || { echo "error: checksum entry missing for $ASSET" >&2; exit 1; }
if [ "$OS" = "Darwin" ]; then
  ACTUAL=$(shasum -a 256 "$TMP_DIR/$ASSET" | awk '{print $1}')
else
  ACTUAL=$(sha256sum "$TMP_DIR/$ASSET" | awk '{print $1}')
fi
[ "$ACTUAL" = "$EXPECTED" ] || { echo "error: SHA-256 verification failed for $ASSET" >&2; exit 1; }

run_privileged() {
  if [ "$(id -u)" -eq 0 ]; then
    "$@"
  elif command -v pkexec >/dev/null 2>&1; then
    pkexec "$@"
  elif command -v sudo >/dev/null 2>&1; then
    sudo "$@"
  else
    echo "error: pkexec or sudo is required to install system packages" >&2
    exit 1
  fi
}

echo "Installing UmaJPVPN ${VERSION} (${FORMAT}, ${ARCH})..."
case "$FORMAT" in
  macos)
    if [ "$(id -u)" -eq 0 ]; then
      installer -pkg "$TMP_DIR/$ASSET" -target /
    else
      osascript - "$TMP_DIR/$ASSET" <<'APPLESCRIPT'
on run argv
  set packagePath to quoted form of (item 1 of argv)
  do shell script "/usr/sbin/installer -pkg " & packagePath & " -target /" with administrator privileges
end run
APPLESCRIPT
    fi
    ;;
  archlinux) run_privileged pacman -U --noconfirm "$TMP_DIR/$ASSET" ;;
  deb) run_privileged apt-get install -y "$TMP_DIR/$ASSET" ;;
  rpm)
    if command -v dnf >/dev/null 2>&1; then run_privileged dnf install -y "$TMP_DIR/$ASSET"
    elif command -v zypper >/dev/null 2>&1; then run_privileged zypper --non-interactive install "$TMP_DIR/$ASSET"
    elif command -v yum >/dev/null 2>&1; then run_privileged yum localinstall -y "$TMP_DIR/$ASSET"
    else run_privileged rpm -Uvh "$TMP_DIR/$ASSET"
    fi
    ;;
  appimage)
    BIN_DIR="${XDG_BIN_HOME:-$HOME/.local/bin}"
    APP_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
    mkdir -p "$BIN_DIR" "$APP_DIR"
    install -m 0755 "$TMP_DIR/$ASSET" "$BIN_DIR/umajpvpn.AppImage"
    cat > "$APP_DIR/umajpvpn.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=UmaJPVPN
Comment=VPN Gate client for Uma Musume JP
Exec="$BIN_DIR/umajpvpn.AppImage"
Terminal=false
Categories=Network;
StartupNotify=true
DESKTOP
    chmod 0644 "$APP_DIR/umajpvpn.desktop"
    ;;
esac

echo "UmaJPVPN ${VERSION} installed successfully."
