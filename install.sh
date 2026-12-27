#!/usr/bin/env bash
set -Eeuo pipefail

log() { printf '\033[1;32m[umajpvpn]\033[0m %s\n' "$*"; }
die() { printf '\033[1;31m[error]\033[0m %s\n' "$*" >&2; exit 1; }

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

command -v go >/dev/null 2>&1 || die "Go is required. Install Go from https://go.dev/dl/."
command -v git >/dev/null 2>&1 || die "Git is required."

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

log "Building UmaJPVPN..."
GOTOOLCHAIN=auto go build -trimpath -ldflags="-s -w" -o ./umajpvpn ./cmd/umajpvpn/

log "Installation complete."
printf 'Binary: %s/umajpvpn\n' "$ROOT_DIR"
printf 'Run:    ./umajpvpn\n'
