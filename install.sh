#!/usr/bin/env bash
set -Eeuo pipefail

log() { printf '\033[1;32m[umajpvpn]\033[0m %s\n' "$*"; }
die() { printf '\033[1;31m[error]\033[0m %s\n' "$*" >&2; exit 1; }

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

command -v go >/dev/null 2>&1 || die "Go is required. Install Go from https://go.dev/dl/."
command -v git >/dev/null 2>&1 || die "Git is required."

INSTALL_DIR="${INSTALL_DIR:-${XDG_BIN_HOME:-$HOME/.local/bin}}"
[[ -n "$INSTALL_DIR" ]] || die "Installation directory cannot be empty."
mkdir -p "$INSTALL_DIR"

if ! command -v nslookup >/dev/null 2>&1; then
  log "nslookup not found; attempting to install DNS utilities."
  if command -v apt-get >/dev/null 2>&1; then
    sudo apt-get update
    sudo apt-get install -y dnsutils
  elif command -v dnf >/dev/null 2>&1; then
    sudo dnf install -y bind-utils
  elif command -v pacman >/dev/null 2>&1; then
    sudo pacman -Sy --needed --noconfirm bind-tools
  elif command -v zypper >/dev/null 2>&1; then
    sudo zypper --non-interactive install bind-utils
  elif command -v apk >/dev/null 2>&1; then
    sudo apk add bind-tools
  else
    die "nslookup is missing. Install the DNS utilities package for your distribution."
  fi
fi

if ! command -v openvpn >/dev/null 2>&1; then
  log "OpenVPN not found; attempting installation."
  if command -v apt-get >/dev/null 2>&1; then
    sudo apt-get update
    sudo apt-get install -y openvpn
  elif command -v dnf >/dev/null 2>&1; then
    sudo dnf install -y openvpn
  elif command -v pacman >/dev/null 2>&1; then
    sudo pacman -Sy --needed --noconfirm openvpn
  elif command -v zypper >/dev/null 2>&1; then
    sudo zypper --non-interactive install openvpn
  elif command -v apk >/dev/null 2>&1; then
    sudo apk add openvpn
  else
    die "OpenVPN is missing. Install it with your distribution's package manager."
  fi
fi

BUILD_OUTPUT="$(mktemp "${TMPDIR:-/tmp}/umajpvpn.XXXXXX")"
trap 'rm -f "$BUILD_OUTPUT"' EXIT

BUILD_VERSION="$(git describe --tags --abbrev=0 2>/dev/null || printf 'dev')"
BUILD_VERSION="${BUILD_VERSION#v}"

log "Building UmaJPVPN v$BUILD_VERSION..."
GOTOOLCHAIN=auto go build -trimpath -ldflags="-s -w -X main.Version=$BUILD_VERSION" -o "$BUILD_OUTPUT" ./cmd/umajpvpn/

# Install through the native package manager so package removal works normally.
DISTRO_ID=""
if [[ -r /etc/os-release ]]; then
  . /etc/os-release
  DISTRO_ID="${ID:-}"
fi

case "$DISTRO_ID" in
  arch|endeavouros|manjaro)
    command -v makepkg >/dev/null 2>&1 || die "makepkg is required. Install base-devel."
    (cd "$ROOT_DIR/packaging/arch" && makepkg -si --noconfirm)
    log "Installed as an Arch package. Remove with: sudo pacman -R umajpvpn"
    exit 0
    ;;
  debian|ubuntu|linuxmint|pop)
    if ! command -v dpkg-deb >/dev/null 2>&1; then
      die "dpkg-deb is required. Install it with: sudo apt install dpkg-dev"
    fi
    ;;
  fedora|rhel|centos|rocky|almalinux)
    if ! command -v rpmbuild >/dev/null 2>&1; then
      die "rpmbuild is required. Install it with: sudo dnf install rpm-build"
    fi
    ;;
  *)
    die "Unsupported distribution for native package installation: $DISTRO_ID"
    ;;
esac

UMAJ_PVPN_PREBUILT="$BUILD_OUTPUT" "$ROOT_DIR/packaging/linux/build-package.sh"
log "Installed as a native package. Use your package manager to remove it."
exit 0

case ":${PATH:-}:" in
  *":$INSTALL_DIR:"*)
    log "$INSTALL_DIR is already in PATH."
    ;;
  *)
    if [[ "${SHELL##*/}" == "fish" ]] && command -v fish >/dev/null 2>&1; then
      if fish -c 'fish_add_path -U -- "$argv[1]"' "$INSTALL_DIR"; then
        log "Added $INSTALL_DIR to Fish's universal PATH."
      else
        log "Could not update Fish PATH automatically."
        printf 'Run: fish_add_path -U %q\n' "$INSTALL_DIR"
      fi
    else
      log "$INSTALL_DIR is not currently in PATH."
      printf 'Add this to your shell configuration:\n  export PATH="%s:$PATH"\n' "$INSTALL_DIR"
    fi
    ;;
esac

# Register the same app icon and terminal launcher for desktop environments.
DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
ICON_DIR="$DATA_HOME/icons/hicolor/256x256/apps"
APPLICATIONS_DIR="$DATA_HOME/applications"
mkdir -p "$ICON_DIR" "$APPLICATIONS_DIR"
install -m 0644 "$ROOT_DIR/packaging/linux/umajpvpn.png" "$ICON_DIR/umajpvpn.png"
sed "s|^Exec=AppRun$|Exec=\"$INSTALL_DIR/umajpvpn\"|" "$ROOT_DIR/packaging/linux/umajpvpn.desktop" > "$APPLICATIONS_DIR/umajpvpn.desktop"
log "Installed desktop launcher and icon."

log "Installation complete."
printf 'Binary: %s/umajpvpn\n' "$INSTALL_DIR"
printf 'Run:    umajpvpn\n'
