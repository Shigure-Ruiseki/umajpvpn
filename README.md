# UmaJPVPN

UmaJPVPN is a cross-platform desktop client for connecting to Japanese VPN Gate relays for Uma Musume JP.

## Stack

- Go 1.27.5 and Wails v3
- React 19, TypeScript and Vite
- OpenVPN for tunnel lifecycle and API-only split tunneling

## Architecture

UmaJPVPN is a modular Go application. The Wails entry point composes the desktop application and registers the application service. The service exposes JSON DTOs and commands to React; it coordinates the existing VPN Gate, selector, favorites and OpenVPN packages without moving networking or process management into the frontend.

```text
main.go                     Wails application composition and embedded assets
internal/
  app/                      Wails-facing application service, DTOs and updater
  connect/                  OpenVPN lifecycle, routing and API reachability
  favstore/                 Persistent favorites
  selector/                 Japan relay filtering and ranking
  vpngate/                  VPN Gate API client and server models
frontend/
  src/                      React UI
  bindings/                 Generated Wails TypeScript bindings
  dist/                     Embedded production build
```

The frontend communicates through generated Wails service bindings and Wails events. It never invokes OpenVPN, edits routes, or manipulates system networking directly.

## Development

Requirements: Go 1.27.5, Node.js 20.19+ or 22.12+, npm, Task, Wails v3 CLI and platform-native Wails dependencies.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 doctor
task install
task dev
```

Build and verify:

```sh
task build
task test
task frontend:build
```

Use `task build` for desktop binaries. It generates Wails bindings and builds the React production bundle before compiling Go. For a direct GoLand Run configuration (`go run .`), build the frontend once with `npm --prefix frontend ci && npm --prefix frontend run build`; the generated `frontend/dist` directory is local build output and is intentionally ignored by Git, matching SRearHub.

## Installation

Download the latest release from [GitHub Releases](https://github.com/Shigure-Ruiseki/umajpvpn/releases), or use the platform installer script:

**Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.ps1 | iex
```

To install a specific version on Windows, download the script and pass `-Version 1.2.3`:

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.ps1 | Set-Content install.ps1
.\install.ps1 -Version 1.2.3
```

The scripts support `--version` / `-Version` to install a specific release and verify downloaded assets against `SHA256SUMS.txt` before installation. On Linux, the installer selects a DEB, RPM or Arch package based on the available package manager; unsupported distributions use a user-local AppImage installation. On Windows, it installs the per-user MSI. Current release builds and the in-app updater target Linux and Windows; macOS packages are not published.

## Application updates

Release builds use a hybrid updater. The application detects how it was installed and selects one update path:

- **Linux DEB, RPM and Arch packages:** the app checks which package database owns the running executable, then runs the release's `install.sh` with that exact package format. The script downloads the matching package, verifies its SHA-256 checksum and invokes the system package manager with privilege authorization.
- **Linux AppImage and portable binaries:** Wails v3 updater handles the update. AppImages are replaced in place; portable binaries use the dedicated single-payload `*-updater.tar.gz` archive.
- **Windows MSI:** the app detects the per-user MSI installation and runs the release's `install.ps1`, which downloads and verifies the matching architecture-specific MSI before invoking Windows Installer.
- **Windows portable binaries:** Wails v3 updater installs the dedicated single-executable `*-updater.zip` archive.

The installer-script path is selected from the installation type, not merely from the operating system. A failed script update is reported as an error; it does not silently switch to the Wails updater. Development builds intentionally disable automatic updates. Flatpak and Snap installations are not currently handled by this updater.

The release checksum file detects download corruption, but it is not an independent publisher signature. A compromised GitHub release could replace both an asset and its checksum; cryptographic release signing can be added separately.

## VPN behavior

Only `api.games.umamusume.jp` is routed through the VPN. Other traffic continues to use the system's normal network route. OpenVPN must be installed and the application must be allowed to request the required system privileges.

By default, closing the main window hides UmaJPVPN in the system tray so the VPN can keep running. Click the tray icon to reopen the window, or use the tray menu's **Quit** command to exit completely. This behavior can be disabled in **Settings → Minimize to tray on close**; with the option disabled, closing the window exits the application and shuts down the VPN service.

## License

UmaJPVPN is licensed under the **GNU General Public License v3.0 only (GPL-3.0-only)**. See [LICENSE](LICENSE) for the complete license text.
