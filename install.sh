#!/usr/bin/env bash
set -Eeuo pipefail

log() { printf '\033[1;32m[umajpvpn]\033[0m %s\n' "$*"; }
die() { printf '\033[1;31m[error]\033[0m %s\n' "$*" >&2; exit 1; }

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

command -v go >/dev/null 2>&1 || die "Go is required. Install Go from https://go.dev/dl/."
command -v git >/dev/null 2>&1 || die "Git is required."

# Read the distribution metadata before installing system dependencies.
DISTRO_ID=""
DISTRO_LIKE=""
if [[ -r /etc/os-release ]]; then
  . /etc/os-release
  DISTRO_ID="${ID:-}"
  DISTRO_LIKE="${ID_LIKE:-}"
fi

# CachyOS and other Arch derivatives identify themselves through ID_LIKE=arch.
IS_ARCH=false
case " ${DISTRO_ID,,} ${DISTRO_LIKE,,} " in
  *" arch "*) IS_ARCH=true ;;
esac

if ! command -v nslookup >/dev/null 2>&1; then
  log "nslookup not found; attempting to install DNS utilities."
  if command -v apt-get >/dev/null 2>&1; then
    sudo apt-get update
    sudo apt-get install -y dnsutils
  elif command -v dnf >/dev/null 2>&1; then
    sudo dnf install -y bind-utils
  elif [[ "$IS_ARCH" == true ]] && command -v pacman >/dev/null 2>&1; then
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
  elif [[ "$IS_ARCH" == true ]] && command -v pacman >/dev/null 2>&1; then
    sudo pacman -Sy --needed --noconfirm openvpn
  elif command -v zypper >/dev/null 2>&1; then
    sudo zypper --non-interactive install openvpn
  elif command -v apk >/dev/null 2>&1; then
    sudo apk add openvpn
  else
    die "OpenVPN is missing. Install it with your distribution's package manager."
  fi
fi

# Install through the native package manager so package removal works normally.
if [[ "$IS_ARCH" == true ]]; then
  command -v makepkg >/dev/null 2>&1 || die "makepkg is required. Install base-devel."
  (cd "$ROOT_DIR/packaging/arch" && makepkg -si --noconfirm)
  log "Installed as an Arch package. Remove with: sudo pacman -R umajpvpn"
  exit 0
fi

case "$DISTRO_ID" in
  debian|ubuntu|linuxmint|pop)
    if ! command -v dpkg-deb >/dev/null 2>&1; then
      sudo apt-get update
      sudo apt-get install -y dpkg-dev
    fi
    ;;
  fedora|rhel|centos|rocky|almalinux)
    if ! command -v rpmbuild >/dev/null 2>&1; then
      sudo dnf install -y rpm-build
    fi
    ;;
  *)
    die "Unsupported distribution for native package installation: $DISTRO_ID (ID_LIKE: ${DISTRO_LIKE:-none})"
    ;;
esac

BUILD_OUTPUT="$(mktemp "${TMPDIR:-/tmp}/umajpvpn.XXXXXX")"
trap 'rm -f "$BUILD_OUTPUT"' EXIT

BUILD_VERSION="$(git describe --tags --abbrev=0 2>/dev/null || printf 'dev')"
BUILD_VERSION="${BUILD_VERSION#v}"

log "Building UmaJPVPN v$BUILD_VERSION..."
GOTOOLCHAIN=auto go build -trimpath -ldflags="-s -w -X main.Version=$BUILD_VERSION" -o "$BUILD_OUTPUT" ./cmd/umajpvpn/

UMAJ_PVPN_PREBUILT="$BUILD_OUTPUT" bash "$ROOT_DIR/packaging/linux/build-package.sh"
log "Installed as a native package. Use your package manager to remove it."
