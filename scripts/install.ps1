param(
    [string]$Repo = $env:AICMSG_REPO,
    [string]$Version = $env:AICMSG_VERSION,
    [string]$InstallDir = $env:AICMSG_INSTALL_DIR
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($Repo)) {
    $Repo = "dreamreflex/aicmsg"
}
if ([string]::IsNullOrWhiteSpace($Version)) {
    $Version = "latest"
}
if ([string]::IsNullOrWhiteSpace($InstallDir)) {
    if ([System.Runtime.InteropServices.RuntimeInformation]::IsOSPlatform([System.Runtime.InteropServices.OSPlatform]::Windows)) {
        $InstallDir = Join-Path $env:LOCALAPPDATA "aicmsg\bin"
    } else {
        $InstallDir = Join-Path $HOME ".local/bin"
    }
}

if ([System.Runtime.InteropServices.RuntimeInformation]::IsOSPlatform([System.Runtime.InteropServices.OSPlatform]::Windows)) {
    $os = "windows"
} elseif ([System.Runtime.InteropServices.RuntimeInformation]::IsOSPlatform([System.Runtime.InteropServices.OSPlatform]::Linux)) {
    $os = "linux"
} else {
    throw "Unsupported OS"
}

switch ([System.Runtime.InteropServices.RuntimeInformation]::ProcessArchitecture) {
    "X64" { $arch = "amd64" }
    "Arm64" { $arch = "arm64" }
    default { throw "Unsupported architecture: $([System.Runtime.InteropServices.RuntimeInformation]::ProcessArchitecture)" }
}

if ($Version -eq "latest") {
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
    $Version = $release.tag_name
}

if ($os -eq "windows") {
    $asset = "aicmsg-$os-$arch.zip"
    $binary = "aicmsg.exe"
} else {
    $asset = "aicmsg-$os-$arch.tar.gz"
    $binary = "aicmsg"
}

$baseUrl = "https://github.com/$Repo/releases/download/$Version"
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) "aicmsg-install-$([System.Guid]::NewGuid())"
New-Item -ItemType Directory -Force -Path $tmp | Out-Null

try {
    Write-Host "Downloading $Repo $Version ($os/$arch)"
    $archivePath = Join-Path $tmp $asset
    $checksumsPath = Join-Path $tmp "checksums.txt"
    Invoke-WebRequest -Uri "$baseUrl/$asset" -OutFile $archivePath
    Invoke-WebRequest -Uri "$baseUrl/checksums.txt" -OutFile $checksumsPath

    $expected = (Get-Content $checksumsPath | Where-Object { $_ -match "\s$([Regex]::Escape($asset))$" } | ForEach-Object { ($_ -split "\s+")[0] })
    if ([string]::IsNullOrWhiteSpace($expected)) {
        throw "Checksum for $asset not found"
    }
    $actual = (Get-FileHash -Algorithm SHA256 $archivePath).Hash.ToLowerInvariant()
    if ($actual -ne $expected.ToLowerInvariant()) {
        throw "Checksum mismatch for $asset"
    }

    if ($os -eq "windows") {
        Expand-Archive -Path $archivePath -DestinationPath $tmp -Force
    } else {
        tar -xzf $archivePath -C $tmp
    }

    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Copy-Item -Force (Join-Path $tmp $binary) (Join-Path $InstallDir $binary)

    $pathParts = [Environment]::GetEnvironmentVariable("Path", "User") -split [IO.Path]::PathSeparator
    if ($pathParts -notcontains $InstallDir) {
        $newPath = (($pathParts + $InstallDir) | Where-Object { -not [string]::IsNullOrWhiteSpace($_) }) -join [IO.Path]::PathSeparator
        [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
        $env:Path = "$env:Path$([IO.Path]::PathSeparator)$InstallDir"
        Write-Host "Added $InstallDir to user PATH"
    }

    $installed = Join-Path $InstallDir $binary
    Write-Host "Installed: $installed"
    & $installed --version
}
finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
