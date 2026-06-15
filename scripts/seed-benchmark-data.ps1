param(
    [int]$Users = 10000,
    [int]$AccountsPerUser = 2,
    [int]$Merchants = 100,
    [int]$Transactions = 100000,
    [int]$BatchSize = 1000,
    [string]$PostgresHost = "localhost",
    [int]$PostgresPort = 5433,
    [string]$DatabaseUser = "postgres",
    [string]$DatabasePassword = "postgres",
    [string]$SeedPassword = "password123",
    [string]$JavaDsn = "",
    [string]$GoDsn = "",
    [switch]$Append
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($JavaDsn)) {
    $JavaDsn = "host=$PostgresHost user=$DatabaseUser password=$DatabasePassword dbname=banking-system-java port=$PostgresPort sslmode=disable TimeZone=Europe/Skopje"
}

if ([string]::IsNullOrWhiteSpace($GoDsn)) {
    $GoDsn = "host=$PostgresHost user=$DatabaseUser password=$DatabasePassword dbname=banking-system-go port=$PostgresPort sslmode=disable TimeZone=Europe/Skopje"
}

if ([string]::IsNullOrWhiteSpace($env:GOCACHE)) {
    $env:GOCACHE = Join-Path $env:TEMP "banking-system-go-build-cache"
}

$reset = "true"
if ($Append) {
    $reset = "false"
}

$goProject = Join-Path $PSScriptRoot "..\banking-system-go"

function Invoke-BenchmarkSeed {
    param(
        [string]$Name,
        [string]$Dsn
    )

    Write-Host "[seed] Seeding $Name database"
    $arguments = @(
        "run",
        ".\cmd\benchmark-seed",
        "-dsn", $Dsn,
        "-users", $Users,
        "-accounts-per-user", $AccountsPerUser,
        "-merchants", $Merchants,
        "-transactions", $Transactions,
        "-batch-size", $BatchSize,
        "-password", $SeedPassword,
        "-reset=$reset"
    )

    & go @arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Name benchmark seed failed with exit code $LASTEXITCODE"
    }
}

Push-Location $goProject
try {
    Invoke-BenchmarkSeed -Name "Java" -Dsn $JavaDsn
    Invoke-BenchmarkSeed -Name "Go" -Dsn $GoDsn
    Write-Host "[seed] Benchmark seeding complete"
}
finally {
    Pop-Location
}
