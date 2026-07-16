$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
if (-not (Test-Path -LiteralPath (Join-Path $root ".env"))) { throw "请先运行 scripts\setup.ps1 配置数据库" }

Push-Location $root
try {
    pnpm --dir frontend build
    New-Item -ItemType Directory -Force -Path (Join-Path $root "backend\bin") | Out-Null
    go build -o (Join-Path $root "backend\bin\fundanalysis.exe") ./backend/cmd/server
    & (Join-Path $root "backend\bin\fundanalysis.exe")
} finally { Pop-Location }
