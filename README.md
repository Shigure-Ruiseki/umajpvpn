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
  update/                   Release update checks and installation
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
cd frontend && npm run build
```

## VPN behavior

Only `api.games.umamusume.jp` is routed through the VPN. Other traffic continues to use the system's normal network route. OpenVPN must be installed and the application must be allowed to request the required system privileges.

## License

MIT
