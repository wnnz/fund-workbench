$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
Push-Location $root
try {
    go test ./backend/...
    pnpm --dir frontend test
    pnpm --dir frontend build
} finally { Pop-Location }
