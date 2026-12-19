#Requires -Version 5.1
<#
.SYNOPSIS
    Uninstalls the Hemati ASCII Screensaver from Windows.
#>
$ErrorActionPreference = 'Stop'

$destScr = Join-Path $env:WINDIR 'System32\Hemati.scr'

$principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Start-Process -FilePath 'powershell.exe' `
        -ArgumentList "-NoProfile -ExecutionPolicy Bypass -File `"$($MyInvocation.MyCommand.Path)`"" `
        -Verb RunAs
    exit 0
}

$desktopKey = 'HKCU:\Control Panel\Desktop'
$current = (Get-ItemProperty -Path $desktopKey -Name 'SCRNSAVE.EXE' -ErrorAction SilentlyContinue).'SCRNSAVE.EXE'
if ($current -and ($current -ieq $destScr -or $current -like '*Hemati.scr')) {
    Remove-ItemProperty -Path $desktopKey -Name 'SCRNSAVE.EXE' -ErrorAction SilentlyContinue
}

if (Test-Path -LiteralPath $destScr) {
    Remove-Item -LiteralPath $destScr -Force
    Write-Host "Removed $destScr" -ForegroundColor Green
}

$cfgKey = 'HKCU:\Software\HematiScreensaver'
if (Test-Path -LiteralPath $cfgKey) {
    Remove-Item -LiteralPath $cfgKey -Recurse -Force
    Write-Host "Cleared saved settings." -ForegroundColor Green
}

Write-Host "Hemati Screensaver uninstalled." -ForegroundColor Cyan
Start-Sleep -Seconds 2
