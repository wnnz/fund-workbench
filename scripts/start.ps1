$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
if (-not (Test-Path -LiteralPath (Join-Path $root ".env"))) { throw "请先运行 scripts\setup.ps1 配置数据库" }
if (-not (Test-Path -LiteralPath (Join-Path $root ".env.shared-postgres"))) { throw "请先运行 scripts\setup.ps1 配置公共 PostgreSQL" }

Push-Location $root
try {
    docker compose --env-file .env.shared-postgres -f shared-postgres.compose.yaml up -d
    if ($LASTEXITCODE -ne 0) { throw "公共 PostgreSQL 启动失败" }
    $healthy = $false
    for ($attempt = 0; $attempt -lt 45; $attempt++) {
        $state = docker inspect shared-postgres --format '{{.State.Health.Status}}'
        if ($state -eq "healthy") { $healthy = $true; break }
        Start-Sleep -Seconds 1
    }
    if (-not $healthy) { throw "公共 PostgreSQL 未在预期时间内就绪: $state" }
    & (Join-Path $PSScriptRoot "provision-shared-databases.ps1")
    docker compose up -d --build
    if ($LASTEXITCODE -ne 0) { throw "FundWorkbench 启动失败" }
    docker compose --env-file .env.shared-postgres -f shared-postgres.compose.yaml ps
    docker compose ps
} finally { Pop-Location }
