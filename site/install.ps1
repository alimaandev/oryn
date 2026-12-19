<#
.SYNOPSIS
    Installs Oryn, a pixel-art desktop panel and top bar for Windows 10/11.

.DESCRIPTION
    Downloads the latest oryn.exe from GitHub Releases, installs it to
    %LOCALAPPDATA%\Programs\Oryn, creates Start Menu and Desktop shortcuts,
    and launches Oryn. No administrator rights are required.

    One-line install:
        irm https://alimaandev.github.io/oryn/install.ps1 | iex

.PARAMETER InstallDir
    Where to install oryn.exe. Defaults to %LOCALAPPDATA%\Programs\Oryn.

.PARAMETER NoLaunch
    Do not start Oryn after installing.

.PARAMETER NoDesktopShortcut
    Only create the Start Menu shortcut, skip the Desktop one.

.EXAMPLE
    .\install.ps1

.EXAMPLE
    .\install.ps1 -NoLaunch -NoDesktopShortcut
#>
[CmdletBinding()]
param(
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA 'Programs\Oryn'),
    [switch]$NoLaunch,
    [switch]$NoDesktopShortcut
)

$ErrorActionPreference = 'Stop'
try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
} catch { }

$repo = 'alimaandev/oryn'
$exeName = 'oryn.exe'
$downloadUrl = "https://github.com/$repo/releases/latest/download/$exeName"

Write-Host ''
Write-Host '  ORYN installer' -ForegroundColor Yellow
Write-Host '  A pixel-art top bar for Windows 10/11' -ForegroundColor DarkGray
Write-Host ''

# 1. Download to a temp file first so a failed download never breaks an existing install.
$tmp = Join-Path ([IO.Path]::GetTempPath()) ('oryn-' + [Guid]::NewGuid().ToString('N') + '.exe')
Write-Host '  > Downloading latest release...' -NoNewline
try {
    Invoke-WebRequest -Uri $downloadUrl -OutFile $tmp -UseBasicParsing -Headers @{ 'User-Agent' = 'oryn-installer' }
} catch {
    Write-Host ' failed' -ForegroundColor Red
    if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp -Force -ErrorAction SilentlyContinue }
    throw "Could not download Oryn from $downloadUrl. Check your connection and try again. ($($_.Exception.Message))"
}
$size = (Get-Item -LiteralPath $tmp).Length
if ($size -lt 2MB) {
    Remove-Item -LiteralPath $tmp -Force -ErrorAction SilentlyContinue
    throw "Downloaded file looks too small ($size bytes). Aborting."
}
Write-Host (' done ({0:N1} MB)' -f ($size / 1MB)) -ForegroundColor Green

# 2. Close a running instance so the executable can be replaced.
$running = Get-Process -Name 'oryn' -ErrorAction SilentlyContinue
if ($running) {
    Write-Host '  > Closing running Oryn...' -NoNewline
    $running | ForEach-Object { try { $_.CloseMainWindow() | Out-Null } catch { } }
    Start-Sleep -Milliseconds 900
    Get-Process -Name 'oryn' -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
    Start-Sleep -Milliseconds 300
    Write-Host ' done' -ForegroundColor Green
}

# 3. Install.
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$target = Join-Path $InstallDir $exeName
Move-Item -LiteralPath $tmp -Destination $target -Force
Write-Host "  > Installed to $target" -ForegroundColor Green

# 4. Shortcuts.
$shell = New-Object -ComObject WScript.Shell
$startMenu = Join-Path ([Environment]::GetFolderPath('Programs')) 'Oryn.lnk'
$shortcut = $shell.CreateShortcut($startMenu)
$shortcut.TargetPath = $target
$shortcut.WorkingDirectory = $InstallDir
$shortcut.Description = 'Oryn - pixel-art top bar for Windows'
$shortcut.IconLocation = "$target,0"
$shortcut.Save()
Write-Host "  > Start Menu shortcut: $startMenu" -ForegroundColor Green

if (-not $NoDesktopShortcut) {
    $desktop = [Environment]::GetFolderPath('Desktop')
    if ($desktop) {
        $desktopLink = Join-Path $desktop 'Oryn.lnk'
        $shortcut2 = $shell.CreateShortcut($desktopLink)
        $shortcut2.TargetPath = $target
        $shortcut2.WorkingDirectory = $InstallDir
        $shortcut2.Description = 'Oryn - pixel-art top bar for Windows'
        $shortcut2.IconLocation = "$target,0"
        $shortcut2.Save()
        Write-Host "  > Desktop shortcut: $desktopLink" -ForegroundColor Green
    }
}

# 5. Launch.
if (-not $NoLaunch) {
    Start-Process -FilePath $target -WorkingDirectory $InstallDir
    Write-Host '  > Oryn is starting...' -ForegroundColor Green
}

Write-Host ''
Write-Host '  Done! Open the Control Room any time with:  oryn.exe -settings' -ForegroundColor Yellow
Write-Host '  Uninstall: delete the install folder, the Oryn shortcuts, and (optionally) %APPDATA%\Oryn' -ForegroundColor DarkGray
Write-Host ''
