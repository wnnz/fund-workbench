param([switch]$SkipStart)

$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
Push-Location $root
try {
    docker version | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "Docker Desktop 不可用" }
    docker compose version | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "Docker Compose 不可用" }

    $environmentPath = Join-Path $root ".env"
    if (-not (Test-Path -LiteralPath $environmentPath)) {
        $passwordBytes = [Security.Cryptography.RandomNumberGenerator]::GetBytes(18)
        $password = [Convert]::ToBase64String($passwordBytes).Replace('+', 'A').Replace('/', 'B')
        $environment = Get-Content -LiteralPath (Join-Path $root ".env.example") -Raw
        $environment = $environment.Replace("POSTGRES_PASSWORD=change-me", "POSTGRES_PASSWORD=$password")
        $environment = $environment.Replace("postgres://fund_app:change-me@", "postgres://fund_app:$password@")
        [IO.File]::WriteAllText($environmentPath, $environment, [Text.UTF8Encoding]::new($false))
        $password = $null
        Write-Host "已生成 .env 和随机数据库密码。" -ForegroundColor Green
    }

    $sharedEnvironmentPath = Join-Path $root ".env.shared-postgres"
    if (-not (Test-Path -LiteralPath $sharedEnvironmentPath)) {
        $passwordBytes = [Security.Cryptography.RandomNumberGenerator]::GetBytes(24)
        $password = [Convert]::ToBase64String($passwordBytes).Replace('+', 'A').Replace('/', 'B')
        $environment = Get-Content -LiteralPath (Join-Path $root ".env.shared-postgres.example") -Raw
        $environment = $environment.Replace("SHARED_POSTGRES_PASSWORD=change-me", "SHARED_POSTGRES_PASSWORD=$password")
        [IO.File]::WriteAllText($sharedEnvironmentPath, $environment, [Text.UTF8Encoding]::new($false))
        $password = $null
        Write-Host "已生成公共 PostgreSQL 管理员配置。" -ForegroundColor Green
    }

    if (-not $SkipStart) {
        & (Join-Path $PSScriptRoot "start.ps1")
    } else {
        Write-Host "Docker 配置已准备完成。" -ForegroundColor Green
    }
} finally { Pop-Location }
