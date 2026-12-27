# UmaJPVPN

A terminal VPN Gate client for playing **Uma Musume JP** through Japanese VPN relays.

## Features

- **API split tunneling:** only `api.games.umamusume.jp` goes through the VPN; other traffic uses your normal connection.
- **Japan VPN Gate list:** browse Japanese relays, sort by speed, auto-connect, and save favorites.
- **In-app update:** press `u` when an update is available to download, verify, install, and restart.

## Installation

Download the latest release from [GitHub Releases](https://github.com/Shigure-Ruiseki/umajpvpn/releases/latest).

### Linux

**Install from source:**

Requires Git and Go. Clone the repository and run the installer:

```bash
git clone https://github.com/Shigure-Ruiseki/umajpvpn.git
cd umajpvpn
chmod +x install.sh
./install.sh
```

The installer builds a native package and installs it through the distribution package manager. The binary, desktop launcher, and icon are therefore tracked by the package manager and are removed when you uninstall UmaJPVPN. OpenVPN and DNS utilities are installed as system dependencies when missing.

**Remove using your package manager:**

| Distribution | Remove command |
| --- | --- |
| Debian / Ubuntu | `sudo apt remove umajpvpn` |
| Fedora | `sudo dnf remove umajpvpn` |
| Arch Linux | `sudo pacman -R umajpvpn` |

**Install on Arch Linux directly:**

```bash
cd packaging/arch
makepkg -si
```

The PKGBUILD builds from the corresponding Git tag and declares `openvpn` and `bind-tools` as dependencies.

**Install a native release package:**

Download the matching package from [GitHub Releases](https://github.com/Shigure-Ruiseki/umajpvpn/releases/latest):

- Debian / Ubuntu: `umajpvpn-<version>-linux-amd64.deb` or `umajpvpn-<version>-linux-arm64.deb`

  ```bash
  sudo apt install ./umajpvpn-<version>-linux-amd64.deb
  ```

- Fedora: `umajpvpn-<version>-linux-amd64.rpm` or `umajpvpn-<version>-linux-arm64.rpm`

  ```bash
  sudo dnf install ./umajpvpn-<version>-linux-amd64.rpm
  ```

These packages register UmaJPVPN with the system package manager, so use the removal commands in the table above.

**Portable option:** the AppImage can run without installation, but it is not registered with the system package manager and must be removed by deleting the AppImage file.

### Windows

Download and run `umajpvpn-windows-amd64.msi`. It adds a UmaJPVPN shortcut to the Start Menu. OpenVPN must be installed separately and available on PATH.

### macOS

Download and install `umajpvpn-macos-universal.pkg`. It installs both the universal CLI binary and a UmaJPVPN app in Applications; launching the app opens Terminal:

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
