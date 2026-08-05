param(
    [string]$FundEnvironmentPath = (Join-Path (Split-Path $PSScriptRoot -Parent) ".env"),
    [string]$OrdoEnvironmentPath = "D:\Dev\WeaveRun\.env"
)

$ErrorActionPreference = "Stop"

function Get-DatabaseUri([string]$Path) {
    if (-not (Test-Path -LiteralPath $Path)) { return $null }
    $line = Get-Content -LiteralPath $Path | Where-Object { $_ -match '^DATABASE_URL=' } | Select-Object -First 1
    if (-not $line) { throw "$Path 中缺少 DATABASE_URL" }
    [Uri]($line -replace '^DATABASE_URL=', '')
}

function Ensure-Database([Uri]$Uri, [string[]]$Extensions = @()) {
    $username = ($Uri.UserInfo -split ':', 2)[0]
    $encodedPassword = ($Uri.UserInfo -split ':', 2)[1]
    $password = [Uri]::UnescapeDataString($encodedPassword)
    $database = $Uri.AbsolutePath.TrimStart('/')
    if ($username -notmatch '^[a-zA-Z_][a-zA-Z0-9_]*$' -or $database -notmatch '^[a-zA-Z_][a-zA-Z0-9_]*$') {
        throw "数据库用户和数据库名只能包含字母、数字及下划线"
    }
    $escapedPassword = $password.Replace("'", "''")
    $roleSql = @"
DO `$provision`$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$username') THEN
        CREATE ROLE $username LOGIN PASSWORD '$escapedPassword';
    END IF;
END
`$provision`$;
ALTER ROLE $username LOGIN PASSWORD '$escapedPassword' NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION;
"@
    $roleSql | docker exec -i shared-postgres psql -v ON_ERROR_STOP=1 -U shared_admin -d postgres | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "创建或更新数据库角色 $username 失败" }

    $databaseExists = docker exec shared-postgres psql -U shared_admin -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='$database'"
    if ($LASTEXITCODE -ne 0) { throw "检查数据库 $database 失败" }
    if ($databaseExists -ne "1") {
        "CREATE DATABASE $database OWNER $username;" | docker exec -i shared-postgres psql -v ON_ERROR_STOP=1 -U shared_admin -d postgres | Out-Null
        if ($LASTEXITCODE -ne 0) { throw "创建数据库 $database 失败" }
    }
    "ALTER DATABASE $database OWNER TO $username;" | docker exec -i shared-postgres psql -v ON_ERROR_STOP=1 -U shared_admin -d postgres | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "更新数据库 $database 所有者失败" }

    foreach ($extension in $Extensions) {
        if ($extension -notmatch '^[a-zA-Z_][a-zA-Z0-9_]*$') { throw "扩展名无效: $extension" }
        "CREATE EXTENSION IF NOT EXISTS $extension;" | docker exec -i shared-postgres psql -v ON_ERROR_STOP=1 -U shared_admin -d $database | Out-Null
        if ($LASTEXITCODE -ne 0) { throw "在 $database 中启用 $extension 失败" }
    }
    $password = $null
}

$fundUri = Get-DatabaseUri $FundEnvironmentPath
if ($fundUri) { Ensure-Database $fundUri }

$ordoUri = Get-DatabaseUri $OrdoEnvironmentPath
if ($ordoUri) { Ensure-Database $ordoUri -Extensions @("vector", "pg_trgm") }
