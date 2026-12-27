$ErrorActionPreference = "Stop"

$Repo   = "Shigure-Ruiseki/umajpvpn"
$AppDir = Join-Path $env:LOCALAPPDATA "UmaJPVPN"
$Exe    = Join-Path $AppDir "umajpvpn.exe"

Write-Host "==> umajpvpn installer" -ForegroundColor Cyan

try {
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ "User-Agent" = "umajpvpn-installer" }
    $version = $release.tag_name.TrimStart("v")
    Write-Host "==> Latest version: v$version" -ForegroundColor Green
} catch {
    Write-Host "==> ERROR: could not query GitHub releases: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

if (Test-Path $Exe) {
    try {
        $current = & $Exe --version 2>&1 | Out-String
        if ($current -match "\d+\.\d+\.\d+") {
            $installedVersion = $Matches[0]
            if ($installedVersion -eq $version) {
                Write-Host "==> umajpvpn already at v$version 窶・nothing to do." -ForegroundColor Green
                exit 0
            } else {
                Write-Host "==> Updating umajpvpn v$installedVersion -> v$version" -ForegroundColor Yellow
            }
        }
    } catch {
        Write-Host "==> Could not query installed version, will reinstall." -ForegroundColor Yellow
    }
}

$assetUrl = "https://github.com/$Repo/releases/download/v$version/umajpvpn-windows-amd64.exe"
$iconUrl = "https://github.com/$Repo/releases/download/v$version/umajpvpn-windows-amd64.ico"
$tmp = Join-Path $env:TEMP "umajpvpn-download.exe"
$iconTmp = Join-Path $env:TEMP "umajpvpn-icon.ico"
Write-Host "==> Downloading v$version ..." -ForegroundColor Cyan
try {
    Invoke-WebRequest -Uri $assetUrl -OutFile $tmp -UseBasicParsing
} catch {
    Write-Host "==> ERROR: download failed: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

New-Item -ItemType Directory -Force -Path $AppDir | Out-Null
try {
    Invoke-WebRequest -Uri $iconUrl -OutFile $iconTmp -UseBasicParsing
    Move-Item -Force $iconTmp (Join-Path $AppDir "umajpvpn.ico")
} catch {
    Write-Host "==> WARNING: could not download the app icon: $($_.Exception.Message)" -ForegroundColor Yellow
}
Move-Item -Force $tmp $Exe

if (Test-Path (Join-Path $AppDir "umajpvpn.ico")) {
    $startMenu = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs"
    New-Item -ItemType Directory -Force -Path $startMenu | Out-Null
    $shortcutPath = Join-Path $startMenu "UmaJPVPN.lnk"
    $shell = New-Object -ComObject WScript.Shell
    $shortcut = $shell.CreateShortcut($shortcutPath)
    $shortcut.TargetPath = $Exe
    $shortcut.WorkingDirectory = $AppDir
    $shortcut.Description = "VPN Gate client for Uma Musume JP"
    $shortcut.IconLocation = "$(Join-Path $AppDir 'umajpvpn.ico'),0"
    $shortcut.Save()
}

$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$AppDir*") {
    $newPath = if ([string]::IsNullOrEmpty($userPath)) { $AppDir } else { "$userPath;$AppDir" }
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "==> Added ""$AppDir"" to your user PATH (new terminals only)." -ForegroundColor Yellow
} else {
    Write-Host "==> ""$AppDir"" already in PATH." -ForegroundColor Gray
}

Write-Host "==> umajpvpn v$version installed at:" -ForegroundColor Green
Write-Host "    $Exe"
Write-Host "==> Open a NEW terminal and run:  umajpvpn" -ForegroundColor Cyan