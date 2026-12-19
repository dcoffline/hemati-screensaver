#Requires -Version 5.1
<#
.SYNOPSIS
    Installs the Hemati ASCII Screensaver on Windows 10/11 (x64).
#>
$ErrorActionPreference = 'Stop'

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$sourceScr = Join-Path $scriptDir 'Hemati.scr'
$destScr   = Join-Path $env:WINDIR 'System32\Hemati.scr'

if (-not (Test-Path -LiteralPath $sourceScr)) {
    Write-Host "ERROR: Could not find Hemati.scr next to this installer." -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit 1
}

# Re-launch elevated if not already running as Administrator.
$principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Write-Host "Requesting Administrator permission to install Hemati.scr into System32..." -ForegroundColor Cyan
    Start-Process -FilePath 'powershell.exe' `
        -ArgumentList "-NoProfile -ExecutionPolicy Bypass -File `"$($MyInvocation.MyCommand.Path)`"" `
        -Verb RunAs
    exit 0
}

Write-Host "Installing Hemati ASCII Screensaver..." -ForegroundColor Green

# Remove Mark-of-the-Web if transferred over network/zip.
try { Unblock-File -LiteralPath $sourceScr -ErrorAction SilentlyContinue } catch {}

Copy-Item -LiteralPath $sourceScr -Destination $destScr -Force
try { Unblock-File -LiteralPath $destScr -ErrorAction SilentlyContinue } catch {}

# Select Hemati as the active Windows screensaver for the current user.
$desktopKey = 'HKCU:\Control Panel\Desktop'
Set-ItemProperty -Path $desktopKey -Name 'SCRNSAVE.EXE' -Value $destScr
Set-ItemProperty -Path $desktopKey -Name 'ScreenSaveActive' -Value '1'

# Only set a default timeout (5 minutes) if none is currently configured.
$existingTimeout = (Get-ItemProperty -Path $desktopKey -Name 'ScreenSaveTimeOut' -ErrorAction SilentlyContinue).ScreenSaveTimeOut
if (-not $existingTimeout -or [int]$existingTimeout -le 0) {
    Set-ItemProperty -Path $desktopKey -Name 'ScreenSaveTimeOut' -Value '300'
}

Write-Host ""
Write-Host "Installed to: $destScr" -ForegroundColor Cyan
Write-Host "Opening Windows Screen Saver Settings..." -ForegroundColor Green

Start-Process -FilePath 'rundll32.exe' -ArgumentList "desk.cpl,InstallScreenSaver $destScr"
