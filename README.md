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
  app/                      Wails-facing application service and DTOs
  connect/                  OpenVPN lifecycle, routing and API reachability
  favstore/                 Persistent favorites
  selector/                 Japan relay filtering and ranking
  app/                      Wails services, release updater and native installers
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

**Linux / macOS**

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

The scripts support `--version` / `-Version` to install a specific release and verify downloaded assets against `SHA256SUMS.txt` before installation. Linux selects DEB, RPM or Arch packages from the available package manager (with a user-local AppImage fallback); macOS uses the native PKG installer; Windows installs the per-user MSI.

## Application updates

Release builds use a hybrid updater. Wails v3 handles portable binaries and Linux AppImages through dedicated single-payload release assets. Package-managed Linux installations (DEB, RPM and Arch), Windows MSI installations, and macOS PKG installations download and execute the matching installer script from the exact release tag (`install.sh` or `install.ps1`). The scripts select the package matching the detected installation format, verify its SHA-256 checksum, and invoke the native installer. Development builds intentionally disable automatic updates.

The release checksum file detects download corruption, but it is not an independent publisher signature. A compromised GitHub release could replace both an asset and its checksum; cryptographic release signing can be added separately.

## VPN behavior

Only `api.games.umamusume.jp` is routed through the VPN. Other traffic continues to use the system's normal network route. OpenVPN must be installed and the application must be allowed to request the required system privileges.

## License

MIT
