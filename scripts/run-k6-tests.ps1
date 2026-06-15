param(
    [ValidateSet("Java", "Go", "Both")]
    [string]$Target = "Both",
    [ValidateSet("auth-read", "money-movement", "purchases", "fraud-spike", "admin-reads", "normal-day")]
    [string]$Scenario = "normal-day",
    [ValidateSet("Auto", "Local", "Docker")]
    [string]$Runner = "Auto",
    [string]$JavaBaseUrl = "http://localhost:8080/api/v1",
    [string]$GoBaseUrl = "http://localhost:8081/api/v1",
    [int]$UserPoolSize = 1000,
    [int]$UserPoolStart = 1,
    [int]$AccountsPerUser = 2,
    [int]$MerchantCount = 100,
    [string]$Duration = "2m",
    [int]$Vus = 10,
    [int]$ReadVus = 20,
    [int]$MoneyVus = 8,
    [int]$PurchaseVus = 12,
    [int]$FraudVus = 2,
    [int]$AdminVus = 2,
    [decimal]$ThinkTimeSeconds = 0.1,
    [string]$ResultsDir = "load-test-results/k6",
    [string[]]$AdditionalK6Args = @()
)

$ErrorActionPreference = "Stop"

$repoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")
$localK6 = Get-Command k6 -ErrorAction SilentlyContinue
$effectiveRunner = $Runner
if ($Runner -eq "Auto") {
    if ($null -ne $localK6) {
        $effectiveRunner = "Local"
    }
    else {
        $effectiveRunner = "Docker"
    }
}

if ($effectiveRunner -eq "Local" -and $null -eq $localK6) {
    throw "k6 is not installed or not on PATH. Use -Runner Docker or install k6."
}

$scenarioMap = @{
    "auth-read" = "auth-read.js"
    "money-movement" = "money-movement.js"
    "purchases" = "purchases.js"
    "fraud-spike" = "fraud-spike.js"
    "admin-reads" = "admin-reads.js"
    "normal-day" = "normal-day.js"
}

$scriptPath = Join-Path $repoRoot "load-tests\k6\scenarios\$($scenarioMap[$Scenario])"
$resultRoot = Join-Path $repoRoot $ResultsDir
New-Item -ItemType Directory -Force -Path $resultRoot | Out-Null

$targets = @()
if ($Target -eq "Both") {
    $targets = @(
        @{ Name = "java"; BaseUrl = $JavaBaseUrl },
        @{ Name = "go"; BaseUrl = $GoBaseUrl }
    )
}
elseif ($Target -eq "Java") {
    $targets = @(@{ Name = "java"; BaseUrl = $JavaBaseUrl })
}
else {
    $targets = @(@{ Name = "go"; BaseUrl = $GoBaseUrl })
}

function Set-K6Environment {
    param([string]$BaseUrl)

    $env:BASE_URL = $BaseUrl
    $env:USER_POOL_START = [string]$UserPoolStart
    $env:USER_POOL_SIZE = [string]$UserPoolSize
    $env:ACCOUNTS_PER_USER = [string]$AccountsPerUser
    $env:MERCHANT_COUNT = [string]$MerchantCount
    $env:DURATION = $Duration
    $env:VUS = [string]$Vus
    $env:READ_VUS = [string]$ReadVus
    $env:MONEY_VUS = [string]$MoneyVus
    $env:PURCHASE_VUS = [string]$PurchaseVus
    $env:FRAUD_VUS = [string]$FraudVus
    $env:ADMIN_VUS = [string]$AdminVus
    $env:THINK_TIME_SECONDS = [string]$ThinkTimeSeconds
}

function Convert-BaseUrlForDocker {
    param([string]$BaseUrl)

    return $BaseUrl `
        -replace "://localhost", "://host.docker.internal" `
        -replace "://127\.0\.0\.1", "://host.docker.internal"
}

function Invoke-LocalK6 {
    param(
        [string]$SummaryPath
    )

    $arguments = @("run", "--summary-export", $SummaryPath) + $AdditionalK6Args + @($scriptPath)
    & k6 @arguments
    if ($LASTEXITCODE -ne 0) {
        throw "k6 failed with exit code $LASTEXITCODE"
    }
}

function Invoke-DockerK6 {
    param(
        [string]$BaseUrl,
        [string]$SummaryFileName
    )

    $dockerBaseUrl = Convert-BaseUrlForDocker -BaseUrl $BaseUrl
    $scriptsPath = Join-Path $repoRoot "load-tests\k6"
    $summaryContainerPath = "/results/$SummaryFileName"
    $scenarioContainerPath = "/scripts/scenarios/$($scenarioMap[$Scenario])"

    $arguments = @(
        "run",
        "--rm",
        "-e", "BASE_URL=$dockerBaseUrl",
        "-e", "USER_POOL_START=$UserPoolStart",
        "-e", "USER_POOL_SIZE=$UserPoolSize",
        "-e", "ACCOUNTS_PER_USER=$AccountsPerUser",
        "-e", "MERCHANT_COUNT=$MerchantCount",
        "-e", "DURATION=$Duration",
        "-e", "VUS=$Vus",
        "-e", "READ_VUS=$ReadVus",
        "-e", "MONEY_VUS=$MoneyVus",
        "-e", "PURCHASE_VUS=$PurchaseVus",
        "-e", "FRAUD_VUS=$FraudVus",
        "-e", "ADMIN_VUS=$AdminVus",
        "-e", "THINK_TIME_SECONDS=$ThinkTimeSeconds",
        "-v", "${scriptsPath}:/scripts:ro",
        "-v", "${resultRoot}:/results",
        "grafana/k6:latest",
        "run",
        "--summary-export", $summaryContainerPath
    ) + $AdditionalK6Args + @($scenarioContainerPath)

    & docker @arguments
    if ($LASTEXITCODE -ne 0) {
        throw "Docker k6 failed with exit code $LASTEXITCODE"
    }
}

foreach ($targetConfig in $targets) {
    Set-K6Environment -BaseUrl $targetConfig.BaseUrl

    $timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
    $summaryFileName = "$($targetConfig.Name)-$Scenario-$timestamp.json"
    $summaryPath = Join-Path $resultRoot $summaryFileName
    Write-Host "[k6] Running $Scenario against $($targetConfig.Name) at $($targetConfig.BaseUrl) with $effectiveRunner runner"

    try {
        if ($effectiveRunner -eq "Local") {
            Invoke-LocalK6 -SummaryPath $summaryPath
        }
        else {
            Invoke-DockerK6 -BaseUrl $targetConfig.BaseUrl -SummaryFileName $summaryFileName
        }
    }
    catch {
        throw "k6 scenario '$Scenario' failed for $($targetConfig.Name): $($_.Exception.Message)"
    }

    Write-Host "[k6] Summary exported to $summaryPath"
}
