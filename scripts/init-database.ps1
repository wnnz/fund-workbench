param(
    [string]$AdminUser = "postgres",
    [string]$AppUser = "fund_app",
    [string]$Database = "fund_analysis",
    [int]$Port = 5432,
    [string]$PsqlPath = "D:\Program Files\PostgreSQL\18\bin\psql.exe"
)

$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent

if (-not (Test-Path -LiteralPath $PsqlPath)) {
    throw "找不到 psql: $PsqlPath"
}
if ($AppUser -notmatch '^[a-zA-Z_][a-zA-Z0-9_]*$' -or $Database -notmatch '^[a-zA-Z_][a-zA-Z0-9_]*$') {
    throw "数据库用户和数据库名只能包含字母、数字及下划线"
}

function Convert-SecureStringToPlainText([Security.SecureString]$Value) {
    $pointer = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($Value)
    try { [Runtime.InteropServices.Marshal]::PtrToStringBSTR($pointer) }
    finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($pointer) }
}

$adminPassword = Convert-SecureStringToPlainText (Read-Host "PostgreSQL 管理员 $AdminUser 的密码" -AsSecureString)
$appPassword = Convert-SecureStringToPlainText (Read-Host "为应用用户 $AppUser 设置密码（至少10位）" -AsSecureString)
if ($appPassword.Length -lt 10) { throw "应用数据库密码至少需要10位" }

try {
    $env:PGPASSWORD = $adminPassword
    $roleExists = & $PsqlPath -w -h 127.0.0.1 -p $Port -U $AdminUser -d postgres -Atc "SELECT 1 FROM pg_roles WHERE rolname='$AppUser'"
    $escapedAppPassword = $appPassword.Replace("'", "''")
    if ($roleExists -ne "1") {
        "CREATE ROLE $AppUser LOGIN PASSWORD '$escapedAppPassword';" | & $PsqlPath -w -h 127.0.0.1 -p $Port -U $AdminUser -d postgres
        if ($LASTEXITCODE -ne 0) { throw "创建数据库用户失败" }
    } else {
        "ALTER ROLE $AppUser PASSWORD '$escapedAppPassword';" | & $PsqlPath -w -h 127.0.0.1 -p $Port -U $AdminUser -d postgres
        if ($LASTEXITCODE -ne 0) { throw "更新数据库用户密码失败" }
    }

    $databaseExists = & $PsqlPath -w -h 127.0.0.1 -p $Port -U $AdminUser -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='$Database'"
    if ($databaseExists -ne "1") {
        & $PsqlPath -w -h 127.0.0.1 -p $Port -U $AdminUser -d postgres -c "CREATE DATABASE $Database OWNER $AppUser;"
        if ($LASTEXITCODE -ne 0) { throw "创建数据库失败" }
    }
} finally {
    Remove-Item Env:PGPASSWORD -ErrorAction SilentlyContinue
    $adminPassword = $null
}

$encodedPassword = [Uri]::EscapeDataString($appPassword)
$environment = Get-Content -LiteralPath (Join-Path $root ".env.example") -Raw
$environment = $environment -replace 'DATABASE_URL=.*', "DATABASE_URL=postgres://${AppUser}:${encodedPassword}@127.0.0.1:${Port}/${Database}?sslmode=disable"
[IO.File]::WriteAllText((Join-Path $root ".env"), $environment, [Text.UTF8Encoding]::new($false))
$appPassword = $null

Push-Location $root
try {
    go run ./backend/cmd/fundctl migrate
} finally { Pop-Location }

Write-Host "PostgreSQL 数据库和 .env 已配置完成。" -ForegroundColor Green
