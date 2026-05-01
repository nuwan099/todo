# build.ps1 — Two-step production build for todo (Epic 7 / Story 7.7)
#
# Step 1: Build the React SPA (produces web/dist/)
# Step 2: Embed web/dist into the Go binary via //go:embed
#
# Usage:
#   .\build.ps1            # builds todo.exe in the repo root
#   .\build.ps1 -SkipWeb   # skip npm build (use when web/ hasn't changed)
#
# Prerequisites:
#   - Node.js + npm installed and on PATH (for step 1)
#   - Go 1.26+ installed (for step 2)

param(
    [switch]$SkipWeb
)

$ErrorActionPreference = "Stop"

if (-not $SkipWeb) {
    Write-Host "==> Building React web UI..." -ForegroundColor Cyan
    Push-Location web
    try {
        npm install
        npm run build
    } finally {
        Pop-Location
    }
    Write-Host "==> web/dist built." -ForegroundColor Green
} else {
    Write-Host "==> Skipping web build (-SkipWeb)." -ForegroundColor Yellow
}

Write-Host "==> Building Go binary (embeds web/dist)..." -ForegroundColor Cyan
go build -o todo.exe .
Write-Host "==> todo.exe built successfully." -ForegroundColor Green
