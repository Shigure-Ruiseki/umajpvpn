#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
VERSION="$(git -C "$ROOT_DIR" describe --tags --abbrev=0 2>/dev/null || true)"
VERSION="${VERSION#v}"
VERSION="${VERSION:-1.0.3}"
ARCH="$(go env GOARCH)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
BIN="$TMP/umajpvpn"

cd "$ROOT_DIR"
if [[ -n "${UMAJ_PVPN_PREBUILT:-}" ]]; then
  install -m 0755 "$UMAJ_PVPN_PREBUILT" "$BIN"
else
  GOTOOLCHAIN=auto go build -trimpath -ldflags="-s -w -X main.Version=$VERSION" -o "$BIN" ./cmd/umajpvpn/
fi

case "$( . /etc/os-release 2>/dev/null; printf '%s' "${ID:-}")" in
  debian|ubuntu|linuxmint|pop)
    command -v dpkg-deb >/dev/null || { echo "Install dpkg-deb (dpkg-dev)." >&2; exit 1; }
    case "$ARCH" in amd64) DEB_ARCH=amd64;; arm64) DEB_ARCH=arm64;; *) echo "Unsupported Debian architecture: $ARCH" >&2; exit 1;; esac
    PKG="$TMP/pkg"
    install -Dm755 "$BIN" "$PKG/usr/bin/umajpvpn"
    install -Dm644 "$ROOT_DIR/packaging/linux/umajpvpn.desktop" "$TMP/umajpvpn.desktop"
    mkdir -p "$PKG/usr/share/applications"
    sed -e 's|^Exec=AppRun$|Exec=/usr/bin/umajpvpn|' -e 's|^Icon=.*$|Icon=/usr/share/icons/hicolor/256x256/apps/umajpvpn.png|' "$TMP/umajpvpn.desktop" > "$PKG/usr/share/applications/umajpvpn.desktop"
    install -Dm644 "$ROOT_DIR/packaging/linux/umajpvpn.png" "$PKG/usr/share/icons/hicolor/256x256/apps/umajpvpn.png"
    mkdir -p "$PKG/DEBIAN"
    cat > "$PKG/DEBIAN/control" <<EOF
Package: umajpvpn
Version: $VERSION
Section: net
Priority: optional
Architecture: $DEB_ARCH
Depends: openvpn, dnsutils
Maintainer: Shigure-Ruiseki
Description: Terminal VPN Gate client for Uma Musume JP
 Routes the game API through Japanese VPN Gate relays.
EOF
    dpkg-deb --root-owner-group --build "$PKG" "$TMP/umajpvpn.deb"
    sudo apt-get install -y "$TMP/umajpvpn.deb"
    ;;
  fedora|rhel|centos|rocky|almalinux)
    command -v rpmbuild >/dev/null || { echo "Install rpm-build first: sudo dnf install rpm-build" >&2; exit 1; }
    case "$ARCH" in amd64) RPM_ARCH=x86_64;; arm64) RPM_ARCH=aarch64;; *) echo "Unsupported RPM architecture: $ARCH" >&2; exit 1;; esac
    mkdir -p "$TMP"/{BUILD,BUILDROOT,RPMS,SOURCES,SPECS,SRPMS}
    cp "$BIN" "$TMP/SOURCES/umajpvpn"
    cp "$ROOT_DIR/packaging/linux/umajpvpn."{desktop,png} "$TMP/SOURCES/"
    sed "s/^Version:.*/Version:        $VERSION/" "$ROOT_DIR/packaging/fedora/umajpvpn.spec" > "$TMP/SPECS/umajpvpn.spec"
    rpmbuild --define "_topdir $TMP" --target "$RPM_ARCH" -bb "$TMP/SPECS/umajpvpn.spec"
    sudo dnf install -y "$TMP/RPMS/$RPM_ARCH/umajpvpn-$VERSION-1.$(rpm --eval '%{?dist}' | sed 's/^\.//').$RPM_ARCH.rpm" || sudo dnf install -y "$TMP/RPMS/$RPM_ARCH/"*.rpm
    ;;
  *)
    echo "Use packaging/arch/PKGBUILD on Arch Linux: makepkg -si" >&2
    exit 1
    ;;
esac
