# Installation and updates

UmaJPVPN follows the SRearHub distribution model: platform install scripts for first-time installation, Wails v3's updater for portable builds, and native installers for managed Windows/macOS installations.

## Install scripts

Linux and macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.ps1 | iex
```

For a pinned Windows version, download the script and run `.\install.ps1 -Version 1.2.3`.

Both scripts support an explicit release version. Linux selects the architecture-matched DEB, RPM or Arch package based on `apt-get`, `dnf`/`zypper`/`yum`, or `pacman`; unsupported distributions fall back to a user-local AppImage. macOS installs the architecture-matched PKG. Windows installs the per-user MSI under LocalAppData. Every script verifies the selected asset against `SHA256SUMS.txt` before installation.

## In-app updates

Release builds receive `-X main.version=<version>` from the release workflow. Development builds use a non-SemVer version and keep automatic updates disabled.

- Linux DEB/RPM/Arch installation: the app identifies which package manager owns the running executable and installs the matching package through Polkit (`pkexec`).
- Linux AppImage: Wails updater replaces the AppImage selected by `$APPIMAGE`.
- Linux portable binary: Wails updater installs the single-binary `*-updater.tar.gz` payload.
- Windows portable build: Wails updater installs the single-executable `*-updater.zip` payload.
- macOS portable app: Wails updater replaces the `.app` bundle from `*-updater.tar.gz`.
- Windows MSI installation: the app detects its per-user `LocalAppData/UmaJPVPN` location and downloads the matching MSI.
- macOS PKG installation: the app detects the `com.shigure.umajpvpn` installer receipt and downloads the matching PKG.

Native installer updates are staged in the OS temporary directory, SHA-256 verified, then passed to Windows Installer or macOS Installer. The Linux AppImage/portable flows use the Wails updater. Release assets are selected by platform and architecture; the updater archives contain exactly one top-level payload so Wails can safely stage it.

## Release artifacts

| Platform | First-install asset | Wails updater payload |
| --- | --- | --- |
| Linux | `umajpvpn-v<version>-linux-<arch>.deb`, `.rpm`, `.pkg.tar.zst`, `.AppImage`, or `.tar.gz` | Package manager update for managed packages; AppImage itself or `*-linux-<arch>-updater.tar.gz` for portable binaries |
| Windows | `umajpvpn-v<version>-windows-amd64.msi` | `*-windows-amd64-updater.zip` |
| macOS | `umajpvpn-v<version>-macos-<arch>.pkg` | `*-macos-<arch>-updater.tar.gz` |

All release assets are listed in `SHA256SUMS.txt`.

## Integrity note

SHA-256 verification detects accidental corruption and mismatched downloads. Since the checksum file is distributed in the same GitHub Release as the asset, it is not an independent trust anchor against a compromised release account or distribution channel. Publisher signature verification can be added separately by provisioning a signing key in repository secrets and pinning the corresponding public key in release builds.
