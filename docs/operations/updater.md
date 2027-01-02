# Installation and updates

UmaJPVPN currently publishes Linux and Windows release packages. The in-app updater uses a hybrid strategy: Wails v3 updates portable installations, while the platform installer scripts update package-managed installations.

## First-time installation

Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.ps1 | iex
```

To install a pinned Windows version, download the script and run `.\install.ps1 -Version 1.2.3`. The Linux script accepts `--version 1.2.3`.

On Linux, the script selects the architecture-matched DEB, RPM or Arch package based on the available package manager. Unsupported distributions fall back to a user-local AppImage. Windows installs the architecture-matched per-user MSI under LocalAppData. Both scripts verify the selected asset against `SHA256SUMS.txt` before installation.

## In-app updates

Release builds receive `-X main.version=<version>` from the release workflow. Development builds use a non-SemVer version and keep automatic updates disabled.

The updater first identifies the installation type:

- **Linux DEB/RPM/Arch:** checks whether `dpkg-query`, `rpm` or `pacman` owns the running executable. It then downloads `install.sh` from the exact release tag and passes the detected format (`deb`, `rpm` or `archlinux`). The script verifies the package checksum and invokes the corresponding package manager through Polkit (`pkexec`) or `sudo`.
- **Linux AppImage:** Wails updater replaces the AppImage selected by `$APPIMAGE`.
- **Linux portable binary:** Wails updater installs the single-binary `*-updater.tar.gz` payload.
- **Windows MSI:** detects the per-user UmaJPVPN uninstall entry and downloads `install.ps1` from the exact release tag. The script verifies the matching MSI and runs Windows Installer without requiring elevation.
- **Windows portable binary:** Wails updater installs the single-executable `*-updater.zip` payload.

The updater does not silently fall back to a different strategy when an update fails. Flatpak and Snap installations are not currently supported by the in-app updater. macOS is not part of the current release build or updater support.

## Release artifacts

| Platform | First-install asset | In-app update path |
| --- | --- | --- |
| Linux | `umajpvpn-v<version>-linux-<arch>.deb`, `.rpm`, `.pkg.tar.zst`, `.AppImage` or portable `.tar.gz` | DEB/RPM/Arch: `install.sh`; AppImage: replace in place; portable: `*-updater.tar.gz` |
| Windows | `umajpvpn-v<version>-windows-<arch>.msi` | MSI: `install.ps1`; portable: `*-updater.zip` |

All release assets are listed in `SHA256SUMS.txt`.

## Integrity note

SHA-256 verification detects accidental corruption and mismatched downloads. Since the checksum file is distributed in the same GitHub Release as the asset, it is not an independent trust anchor against a compromised release account or distribution channel. Publisher signature verification can be added separately by provisioning a signing key in repository secrets and pinning the corresponding public key in release builds.
