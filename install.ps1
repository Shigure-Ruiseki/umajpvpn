[CmdletBinding()]
param(
    [Parameter()]
    [string]$Version
)

$ErrorActionPreference = 'Stop'
if ($PSVersionTable.PSVersion.Major -lt 6) {
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
}
$Repository = 'Shigure-Ruiseki/umajpvpn'
$ApiBase = "https://api.github.com/repos/$Repository"

if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64' -or $env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') {
    throw 'Windows ARM64 is not supported by the current release packages.'
} elseif ([Environment]::Is64BitOperatingSystem) {
    $Architecture = 'amd64'
} else {
    throw '32-bit Windows is not supported.'
}

if ($Version) {
    $Version = $Version.TrimStart('v')
    if ($Version -notmatch '^[0-9A-Za-z.+-]+$') { throw "Invalid version: $Version" }
    $Release = Invoke-RestMethod -Uri "$ApiBase/releases/tags/v$Version" -Headers @{ Accept = 'application/vnd.github+json' }
} else {
    $Release = Invoke-RestMethod -Uri "$ApiBase/releases/latest" -Headers @{ Accept = 'application/vnd.github+json' }
}

$Tag = $Release.tag_name
$AssetName = "umajpvpn-$Tag-windows-$Architecture.msi"
$Asset = $Release.assets | Where-Object { $_.name -eq $AssetName } | Select-Object -First 1
if (-not $Asset) { throw "Release $Tag does not contain $AssetName" }

$TemporaryDirectory = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $TemporaryDirectory | Out-Null
try {
    $InstallerPath = Join-Path $TemporaryDirectory $AssetName
    $ChecksumPath = Join-Path $TemporaryDirectory 'SHA256SUMS.txt'
    Invoke-WebRequest -Uri $Asset.browser_download_url -OutFile $InstallerPath
    Invoke-WebRequest -Uri "https://github.com/$Repository/releases/download/$Tag/SHA256SUMS.txt" -OutFile $ChecksumPath

    $ChecksumLine = Get-Content -LiteralPath $ChecksumPath | Where-Object {
        $_ -match ('^([a-fA-F0-9]{64})\s+\*?' + [regex]::Escape($AssetName) + '$')
    } | Select-Object -First 1
    if (-not $ChecksumLine) { throw "Checksum entry missing for $AssetName" }
    $ExpectedHash = ($ChecksumLine -split '\s+')[0].ToLowerInvariant()
    $ActualHash = (Get-FileHash -LiteralPath $InstallerPath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($ActualHash -ne $ExpectedHash) { throw "SHA-256 verification failed for $AssetName" }

    Write-Host "Installing UmaJPVPN $Tag ($Architecture)..."
    # The MSI is per-user and installs below LocalAppData; no elevation is needed.
    $Process = Start-Process -FilePath 'msiexec.exe' -ArgumentList @('/i', "`"$InstallerPath`"", '/passive', '/norestart') -Wait -PassThru
    if ($Process.ExitCode -notin @(0, 3010)) { throw "Windows Installer failed with exit code $($Process.ExitCode)" }
    if ($Process.ExitCode -eq 3010) {
        Write-Warning 'Installation succeeded; Windows restart is required to complete it.'
    } else {
        Write-Host "UmaJPVPN $Tag installed successfully."
    }
} finally {
    Remove-Item -LiteralPath $TemporaryDirectory -Recurse -Force -ErrorAction SilentlyContinue
}
