param(
    [string]$ExperimentName = "local",
    [ValidateSet("Java", "Go", "Both")]
    [string]$Target = "Both",
    [ValidateSet("auth-read", "money-movement", "purchases", "fraud-spike", "admin-reads", "normal-day")]
    [string[]]$Scenarios = @("normal-day"),
    [ValidateSet("Auto", "Local", "Docker")]
    [string]$Runner = "Auto",
    [switch]$StartStack,
    [switch]$BuildStack,
    [switch]$SkipSeed,
    [switch]$AppendSeed,
    [switch]$SkipK6,
    [switch]$SkipMetrics,
    [int]$PostgresPort = 5433,
    [int]$JavaPort = 8080,
    [int]$GoPort = 8081,
    [int]$PrometheusPort = 9090,
    [string]$JavaBaseUrl = "",
    [string]$GoBaseUrl = "",
    [string]$PrometheusBaseUrl = "",
    [int]$Users = 1000,
    [int]$AccountsPerUser = 2,
    [int]$Merchants = 100,
    [int]$Transactions = 10000,
    [int]$BatchSize = 1000,
    [string]$Duration = "2m",
    [int]$Vus = 10,
    [int]$ReadVus = 20,
    [int]$MoneyVus = 8,
    [int]$PurchaseVus = 12,
    [int]$FraudVus = 2,
    [int]$AdminVus = 2,
    [decimal]$ThinkTimeSeconds = 0.1,
    [int]$StartupTimeoutSeconds = 120,
    [string[]]$AdditionalK6Args = @()
)

$ErrorActionPreference = "Stop"

$repoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")

if ([string]::IsNullOrWhiteSpace($JavaBaseUrl)) {
    $JavaBaseUrl = "http://localhost:$JavaPort/api/v1"
}
if ([string]::IsNullOrWhiteSpace($GoBaseUrl)) {
    $GoBaseUrl = "http://localhost:$GoPort/api/v1"
}
if ([string]::IsNullOrWhiteSpace($PrometheusBaseUrl)) {
    $PrometheusBaseUrl = "http://localhost:$PrometheusPort"
}

function Write-Step {
    param([string]$Message)
    Write-Host "[experiment] $Message"
}

function Convert-ToSlug {
    param([string]$Value)

    $slug = $Value.ToLowerInvariant() -replace "[^a-z0-9_-]+", "-"
    $slug = $slug.Trim("-")
    if ([string]::IsNullOrWhiteSpace($slug)) {
        return "experiment"
    }
    return $slug
}

function Get-ServiceRoot {
    param([string]$BaseUrl)

    return $BaseUrl.TrimEnd("/") -replace "/api/v1$", ""
}

function Wait-ForHttp {
    param(
        [string]$Name,
        [string]$Url,
        [int]$TimeoutSeconds
    )

    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    $lastError = $null

    while ((Get-Date) -lt $deadline) {
        try {
            $response = Invoke-WebRequest -UseBasicParsing -Uri $Url -TimeoutSec 5
            if ($response.StatusCode -ge 200 -and $response.StatusCode -lt 500) {
                Write-Step "$Name is reachable at $Url"
                return
            }
        }
        catch {
            $lastError = $_.Exception.Message
        }

        Start-Sleep -Seconds 2
    }

    throw "$Name was not reachable at $Url within $TimeoutSeconds seconds. Last error: $lastError"
}

function Invoke-PrometheusQuery {
    param(
        [string]$Name,
        [string]$Query
    )

    $encodedQuery = [uri]::EscapeDataString($Query)
    $uri = "$PrometheusBaseUrl/api/v1/query?query=$encodedQuery"
    $response = Invoke-RestMethod -UseBasicParsing -Uri $uri -TimeoutSec 15

    return [ordered]@{
        name = $Name
        query = $Query
        status = $response.status
        resultType = $response.data.resultType
        result = $response.data.result
    }
}

function Export-MetricsSnapshot {
    param(
        [string]$Name,
        [string]$Path
    )

    $queries = @(
        @{ Name = "targets_up"; Query = "up" },
        @{ Name = "java_request_count"; Query = "sum(http_server_requests_seconds_count)" },
        @{ Name = "java_request_rate_1m"; Query = "sum(rate(http_server_requests_seconds_count[1m]))" },
        @{ Name = "java_p95_latency_1m"; Query = "histogram_quantile(0.95, sum(rate(http_server_requests_seconds_bucket[1m])) by (le))" },
        @{ Name = "go_request_count"; Query = "sum(banking_go_http_requests_total)" },
        @{ Name = "go_request_rate_1m"; Query = "sum(rate(banking_go_http_requests_total[1m]))" },
        @{ Name = "go_p95_latency_1m"; Query = "histogram_quantile(0.95, sum(rate(banking_go_http_request_duration_seconds_bucket[1m])) by (le))" },
        @{ Name = "go_goroutines"; Query = 'go_goroutines{job="go-banking"}' },
        @{ Name = "java_jvm_memory_used"; Query = 'sum(jvm_memory_used_bytes{job="java-banking"})' }
    )

    Write-Step "Capturing $Name Prometheus metrics"
    $snapshot = [ordered]@{
        name = $Name
        capturedAt = (Get-Date).ToString("o")
        prometheus = $PrometheusBaseUrl
        queries = @()
    }

    foreach ($query in $queries) {
        $snapshot.queries += Invoke-PrometheusQuery -Name $query.Name -Query $query.Query
    }

    $snapshot | ConvertTo-Json -Depth 20 | Set-Content -Encoding UTF8 -Path $Path
}

$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
$experimentId = "$(Convert-ToSlug $ExperimentName)-$timestamp"
$experimentRoot = Join-Path $repoRoot "load-test-results\experiments\$experimentId"
$k6ResultsRelative = "load-test-results/experiments/$experimentId/k6"
$k6ResultsRoot = Join-Path $repoRoot $k6ResultsRelative

New-Item -ItemType Directory -Force -Path $experimentRoot | Out-Null
New-Item -ItemType Directory -Force -Path $k6ResultsRoot | Out-Null

$startedAt = Get-Date
$javaRoot = Get-ServiceRoot -BaseUrl $JavaBaseUrl
$goRoot = Get-ServiceRoot -BaseUrl $GoBaseUrl

Write-Step "Experiment id: $experimentId"

if ($StartStack) {
    Write-Step "Starting Docker stack"
    $env:POSTGRES_HOST_PORT = [string]$PostgresPort
    $env:JAVA_HOST_PORT = [string]$JavaPort
    $env:GO_HOST_PORT = [string]$GoPort
    $env:PROMETHEUS_HOST_PORT = [string]$PrometheusPort

    $composeArgs = @("compose", "up", "-d")
    if ($BuildStack) {
        $composeArgs += "--build"
    }

    & docker @composeArgs
    if ($LASTEXITCODE -ne 0) {
        throw "docker compose up failed with exit code $LASTEXITCODE"
    }
}

if ($Target -eq "Java" -or $Target -eq "Both") {
    Wait-ForHttp -Name "Java API" -Url "$javaRoot/actuator/health" -TimeoutSeconds $StartupTimeoutSeconds
}
if ($Target -eq "Go" -or $Target -eq "Both") {
    Wait-ForHttp -Name "Go API" -Url "$goRoot/health" -TimeoutSeconds $StartupTimeoutSeconds
}
if (-not $SkipMetrics) {
    Wait-ForHttp -Name "Prometheus" -Url "$PrometheusBaseUrl/-/ready" -TimeoutSeconds $StartupTimeoutSeconds
}

if (-not $SkipSeed) {
    $seedScript = Join-Path $repoRoot "scripts\seed-benchmark-data.ps1"
    $seedParams = @{
        Users = $Users
        AccountsPerUser = $AccountsPerUser
        Merchants = $Merchants
        Transactions = $Transactions
        BatchSize = $BatchSize
        PostgresPort = $PostgresPort
    }
    if ($AppendSeed) {
        $seedParams.Append = $true
    }

    Write-Step "Seeding benchmark databases"
    & $seedScript @seedParams
    if ($LASTEXITCODE -ne 0) {
        throw "benchmark seeding failed with exit code $LASTEXITCODE"
    }
}
else {
    Write-Step "Skipping benchmark seeding"
}

$metricsBeforePath = Join-Path $experimentRoot "metrics-before.json"
$metricsAfterPath = Join-Path $experimentRoot "metrics-after.json"
if (-not $SkipMetrics) {
    Export-MetricsSnapshot -Name "before" -Path $metricsBeforePath
}

if (-not $SkipK6) {
    $k6Script = Join-Path $repoRoot "scripts\run-k6-tests.ps1"

    foreach ($scenario in $Scenarios) {
        Write-Step "Running k6 scenario '$scenario' against $Target"
        $k6Params = @{
            Scenario = $scenario
            Target = $Target
            Runner = $Runner
            JavaBaseUrl = $JavaBaseUrl
            GoBaseUrl = $GoBaseUrl
            UserPoolSize = $Users
            AccountsPerUser = $AccountsPerUser
            MerchantCount = $Merchants
            Duration = $Duration
            Vus = $Vus
            ReadVus = $ReadVus
            MoneyVus = $MoneyVus
            PurchaseVus = $PurchaseVus
            FraudVus = $FraudVus
            AdminVus = $AdminVus
            ThinkTimeSeconds = $ThinkTimeSeconds
            ResultsDir = $k6ResultsRelative
        }
        if ($AdditionalK6Args.Count -gt 0) {
            $k6Params.AdditionalK6Args = $AdditionalK6Args
        }

        & $k6Script @k6Params

        if ($LASTEXITCODE -ne 0) {
            throw "k6 scenario '$scenario' failed with exit code $LASTEXITCODE"
        }
    }
}
else {
    Write-Step "Skipping k6 execution"
}

if (-not $SkipMetrics) {
    Start-Sleep -Seconds 6
    Export-MetricsSnapshot -Name "after" -Path $metricsAfterPath
}

$finishedAt = Get-Date
$summaryPath = Join-Path $experimentRoot "experiment-summary.json"
$summary = [ordered]@{
    experimentId = $experimentId
    startedAt = $startedAt.ToString("o")
    finishedAt = $finishedAt.ToString("o")
    target = $Target
    scenarios = $Scenarios
    urls = [ordered]@{
        javaBaseUrl = $JavaBaseUrl
        goBaseUrl = $GoBaseUrl
        prometheusBaseUrl = $PrometheusBaseUrl
    }
    seed = [ordered]@{
        skipped = [bool]$SkipSeed
        append = [bool]$AppendSeed
        users = $Users
        accountsPerUser = $AccountsPerUser
        merchants = $Merchants
        transactions = $Transactions
        batchSize = $BatchSize
    }
    k6 = [ordered]@{
        skipped = [bool]$SkipK6
        runner = $Runner
        duration = $Duration
        vus = $Vus
        readVus = $ReadVus
        moneyVus = $MoneyVus
        purchaseVus = $PurchaseVus
        fraudVus = $FraudVus
        adminVus = $AdminVus
        thinkTimeSeconds = $ThinkTimeSeconds
        resultsDirectory = $k6ResultsRelative
    }
    metrics = [ordered]@{
        skipped = [bool]$SkipMetrics
        before = if ($SkipMetrics) { $null } else { $metricsBeforePath }
        after = if ($SkipMetrics) { $null } else { $metricsAfterPath }
    }
}

$summary | ConvertTo-Json -Depth 12 | Set-Content -Encoding UTF8 -Path $summaryPath

Write-Step "Experiment complete"
Write-Step "Summary: $summaryPath"
