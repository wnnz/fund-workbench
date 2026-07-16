param([switch]$SkipDatabase)

$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
Push-Location $root
try {
    go version
    pnpm --version
    go mod download
    pnpm --dir frontend install
    if (-not $SkipDatabase) { & (Join-Path $PSScriptRoot "init-database.ps1") }
    go test ./backend/...
    pnpm --dir frontend test
    pnpm --dir frontend build
    Write-Host "依赖、数据库和构建检查已完成。" -ForegroundColor Green
} finally { Pop-Location }
