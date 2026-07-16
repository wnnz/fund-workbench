param(
    [string]$Username = "admin",
    [string]$DisplayName = "系统管理员"
)

$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
if (-not (Test-Path -LiteralPath (Join-Path $root ".env"))) { throw "请先运行 scripts\setup.ps1 配置数据库" }
Push-Location $root
try { go run ./backend/cmd/fundctl create-admin --username $Username --display-name $DisplayName }
finally { Pop-Location }
