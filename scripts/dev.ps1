$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
if (-not (Test-Path -LiteralPath (Join-Path $root ".env"))) { throw "请先运行 scripts\setup.ps1 配置数据库" }

$backend = Start-Process -FilePath "go" -ArgumentList @("run", "./backend/cmd/server") -WorkingDirectory $root -PassThru -NoNewWindow
try {
    Start-Sleep -Seconds 2
    Push-Location (Join-Path $root "frontend")
    try { pnpm dev }
    finally { Pop-Location }
} finally {
    if (-not $backend.HasExited) { Stop-Process -Id $backend.Id }
}
