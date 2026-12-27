# UmaJPVPN

UmaJPVPN is a terminal-based VPN Gate client for connecting to Japanese VPN relays. It routes **Uma Musume's JP game API** through the VPN; other network traffic continues to use your normal connection.

## Features

- Lists Japan-only VPN Gate servers.
- Sorts servers by speed, auto-connects using the lowest reported ping, and saves favorites.
- Excludes relays whose hostname starts with `public-vpn-`.
- Routes only `api.games.umamusume.jp` through OpenVPN.
- Checks for stable releases in the background at startup. Press `u` when an update is available to download, verify, and install it automatically; the app restarts into the new version.

## Installation

### Windows

Run this command in PowerShell:

```powershell
irm https://raw.githubusercontent.com/Shigure-Ruiseki/umajpvpn/main/install.ps1 | iex
```

The installer downloads the latest release and adds it to your user PATH. Run the same command again to update an existing installation.

### Linux

Clone the repository and run the installer:

```bash
git clone https://github.com/Shigure-Ruiseki/umajpvpn.git
cd umajpvpn
./install.sh
```

The installer builds and installs `umajpvpn` to `~/.local/bin` by default. When run from Fish, it adds that directory to Fish's universal PATH automatically. For other shells, add `~/.local/bin` to your PATH if it is not already there. You can choose another installation directory with `INSTALL_DIR=/path/to/bin ./install.sh`.

To update a source installation, pull the latest changes and rerun the installer from the repository directory:

```bash
git pull --ff-only
./install.sh
```

The script also installs OpenVPN and `nslookup` if they are missing. Go and Git are required; sudo access is only needed when installing missing system packages.

## Usage

Start the application:

```bash
umajpvpn
```

At startup, UmaJPVPN checks GitHub for a newer stable release in the background. If one is found, the TUI shows an update prompt; press `u` to download the matching OS/architecture release, verify its SHA-256 checksum, replace the running executable, and restart into the new version. The update is never installed without the keypress. Network errors and GitHub rate limits are ignored so they do not delay startup or affect VPN functionality. The executable's containing directory must be writable by the current user.

At startup, the application checks that `api.games.umamusume.jp` resolves to an IPv4 address. Linux also updates the managed entry in `/etc/hosts`; Windows uses system DNS and does not modify the hosts file. After an OpenVPN tunnel is established, the application sends a short HTTPS probe to the game API. HTTP 403/451 responses are treated as an explicit access block, and HTTP 429 is reported as rate-limited; connection or TLS failures are reported as unreachable rather than an IP ban. The tunnel is disconnected if the probe fails. Windows requests administrator permission when connecting.

### Keyboard controls

| Key | Action |
| --- | --- |
| `↑` / `k`, `↓` / `j` | Select a server |
| `Enter` | Open server details / Connect |
| `Esc` | Go back / Cancel connection |
| `r` | Refresh server list |
| `f` | Sort by speed |
| `x` | Auto-connect using the lowest reported ping (up to five attempts) |
| `v` | Show favorites only |
| `s` | Toggle favorite |
| `d` | Disconnect |
| `u` | Download and install an available update, then restart |\n| `q` | Quit |

Select a server, press `Enter` to view its details, then press `Enter` again to connect. Press `x` from the server list to auto-connect: UmaJPVPN orders eligible Japan relays by the ping reported by VPN Gate and tries up to five candidates, moving to the next when tunnel establishment or the Game API connectivity check fails. Unknown/non-positive ping values are tried last. This uses VPN Gate's published ping value; it does not actively ICMP-probe every relay. Press `d` to disconnect.

## Project structure

```text
cmd/umajpvpn/       Application entry points and Windows TUI
internal/
  connect/          OpenVPN lifecycle, routing, and API DNS/connectivity checks
  favstore/         Persistent favorite-server storage
  selector/         Japan server filtering
  ui/               Terminal user interface
  updater/          GitHub stable-release version checker
  vpngate/          VPN Gate API client and server data
install.ps1         Windows installer
install.sh          Linux installer
.github/workflows/  Build and test workflow
```

## Requirements

- OpenVPN
- Linux: `nslookup` and sudo access when system packages are missing
- Windows: permission to approve the UAC prompt when connecting

## License

MIT
