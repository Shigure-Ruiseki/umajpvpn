# UmaJPVPN

A terminal VPN Gate client for playing **Uma Musume JP** through Japanese VPN relays.

## Features

- **API split tunneling:** only `api.games.umamusume.jp` goes through the VPN; other traffic uses your normal connection.
- **Japan VPN Gate list:** browse Japanese relays, sort by speed, auto-connect, and save favorites.
- **In-app update:** press `u` when an update is available to download, verify, install, and restart.

## Installation

Download the latest release from [GitHub Releases](https://github.com/Shigure-Ruiseki/umajpvpn/releases/latest).

### Linux

- **x86-64:** download `umajpvpn-linux-amd64.AppImage`, then run:

  ```bash
  chmod +x umajpvpn-linux-amd64.AppImage
  ./umajpvpn-linux-amd64.AppImage
  ```

- **ARM64:** download and extract the `linux-arm64.tar.gz` archive, then run the `umajpvpn` binary.

### Windows

Download and run `umajpvpn-windows-amd64.msi`. OpenVPN must be installed separately and available on PATH.

### macOS

Download and install `umajpvpn-macos-universal.pkg`:

```bash
sudo installer -pkg umajpvpn-macos-universal.pkg -target /
```

Install OpenVPN separately, for example with Homebrew:

```bash
brew install openvpn
```

## Usage

Run:

```bash
umajpvpn
```

| Key | Action |
| --- | --- |
| `↑` / `k`, `↓` / `j` | Select server |
| `Enter` | View details / Connect |
| `r` | Refresh server list |
| `f` | Sort by speed |
| `x` | Auto-connect |
| `v` | Show favorites |
| `s` | Toggle favorite |
| `d` | Disconnect |
| `u` | Install available update |
| `q` | Quit |

Select a server and press `Enter` twice to connect. Press `x` to auto-connect.

## Project structure

```text
cmd/umajpvpn/       Application entry points and Windows TUI
internal/
  connect/          OpenVPN lifecycle, routing, and API DNS/connectivity checks
  favstore/         Persistent favorite-server storage
  selector/         Japan server filtering
  ui/               Terminal user interface
  update/           GitHub release update checks and desktop notifications
  vpngate/          VPN Gate API client and server data
packaging/          AppImage and native installer definitions
install.ps1         Windows installer
install.sh          Linux installer
.github/workflows/  Build and test workflow
```

## Requirements

- OpenVPN
- Linux: `nslookup` and permission to configure system networking
- Windows: permission to approve the UAC prompt when connecting

## License

MIT
