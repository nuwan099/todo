#Requires -Version 5.1
<#
.SYNOPSIS
    Loads todo PowerShell tab completion for the current session.
.DESCRIPTION
    Resolves todo.exe, runs `todo completion powershell`, and evaluates the output via
    Invoke-Expression. Completions match `todo --help`; see README.md for persistence
    and cmd.exe limits.
    Note: this script loads completion for the current session only. To persist across
    sessions, append the Invoke-Expression line printed at the end to your $PROFILE.
.PARAMETER TodoExe
    Path to todo.exe. If omitted, tries ..\todo.exe next to the repo root, then `Get-Command todo`.
.EXAMPLE
    .\scripts\load-completion.ps1
.EXAMPLE
    .\scripts\load-completion.ps1 -TodoExe C:\path\to\todo.exe
#>
param(
    [Parameter(Mandatory = $false)]
    [string] $TodoExe = ""
)

if (-not $TodoExe) {
    $nextToRepo = Join-Path (Split-Path -Parent $PSScriptRoot) "todo.exe"
    if (Test-Path $nextToRepo) {
        $TodoExe = (Resolve-Path $nextToRepo).Path
    }
    else {
        $cmd = Get-Command todo -ErrorAction SilentlyContinue
        if ($cmd) { $TodoExe = $cmd.Path }
    }
}

if (-not $TodoExe -or -not (Test-Path $TodoExe)) {
    Write-Error "todo.exe not found. Build from repo root: go build -o todo.exe .  Then pass -TodoExe or place todo.exe next to the repo root."
    exit 1
}

$TodoExe = (Resolve-Path $TodoExe).Path
$LASTEXITCODE = 0
$scriptText = & $TodoExe completion powershell | Out-String
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}
if ([string]::IsNullOrWhiteSpace($scriptText)) {
    Write-Error "todo completion powershell produced no output; tab completion was not registered."
    exit 1
}
Invoke-Expression $scriptText
$escapedPath = $TodoExe -replace "'", "''"
Write-Host "todo tab completion is active in this session. Add to `$PROFILE to persist:"
Write-Host "  Invoke-Expression ('& ''$escapedPath'' completion powershell' | Out-String)"
