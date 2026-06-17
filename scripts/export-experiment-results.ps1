param(
    [string]$ExperimentPath = "",
    [string]$OutputDir = "",
    [switch]$IncludeRawMetricNames
)

$ErrorActionPreference = "Stop"
$InvariantCulture = [System.Globalization.CultureInfo]::InvariantCulture

$repoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")
$knownScenarios = @("auth-read", "money-movement", "purchases", "fraud-spike", "admin-reads", "normal-day")

function Write-Step {
    param([string]$Message)
    Write-Host "[export] $Message"
}

function Resolve-ExperimentDirectory {
    param([string]$Path)

    if (-not [string]::IsNullOrWhiteSpace($Path)) {
        $resolved = Resolve-Path $Path
        return $resolved.Path
    }

    $experimentsRoot = Join-Path $repoRoot "load-test-results\experiments"
    if (-not (Test-Path $experimentsRoot)) {
        throw "No experiment directory was provided and $experimentsRoot does not exist."
    }

    $latest = Get-ChildItem -Path $experimentsRoot -Directory |
        Where-Object { Test-Path (Join-Path $_.FullName "experiment-summary.json") } |
        Sort-Object LastWriteTime -Descending |
        Select-Object -First 1

    if ($null -eq $latest) {
        throw "No experiment-summary.json files were found under $experimentsRoot."
    }

    return $latest.FullName
}

function Read-JsonFile {
    param([string]$Path)

    if (-not (Test-Path $Path)) {
        return $null
    }

    return Get-Content -Encoding UTF8 -Raw -Path $Path | ConvertFrom-Json
}

function Get-Number {
    param([object]$Value)

    if ($null -eq $Value) {
        return $null
    }

    $text = [string]$Value
    if ([string]::IsNullOrWhiteSpace($text) -or $text -eq "NaN" -or $text -eq "+Inf" -or $text -eq "-Inf") {
        return $null
    }

    try {
        return [double]::Parse($text, $InvariantCulture)
    }
    catch {
        return $null
    }
}

function Format-Cell {
    param([object]$Value)

    if ($null -eq $Value) {
        return ""
    }

    if ($Value -is [double] -or $Value -is [decimal] -or $Value -is [single]) {
        return ([double]$Value).ToString("0.###", $InvariantCulture)
    }

    return [string]$Value
}

function Get-MetricNumber {
    param(
        [object]$Metrics,
        [string]$MetricName,
        [string]$PropertyName
    )

    if ($null -eq $Metrics) {
        return $null
    }

    $metric = $Metrics.PSObject.Properties[$MetricName]
    if ($null -eq $metric) {
        return $null
    }

    $property = $metric.Value.PSObject.Properties[$PropertyName]
    if ($null -eq $property) {
        return $null
    }

    return Get-Number $property.Value
}

function Get-CheckTotals {
    param([object]$RootGroup)

    $passes = 0
    $fails = 0
    if ($null -eq $RootGroup -or $null -eq $RootGroup.checks) {
        return @{ Passes = $passes; Fails = $fails }
    }

    foreach ($checkProperty in $RootGroup.checks.PSObject.Properties) {
        $passes += [int](Get-Number $checkProperty.Value.passes)
        $fails += [int](Get-Number $checkProperty.Value.fails)
    }

    return @{ Passes = $passes; Fails = $fails }
}

function Get-K6Identity {
    param([string]$FileName)

    $baseName = [System.IO.Path]::GetFileNameWithoutExtension($FileName)
    $parts = $baseName -split "-"
    if ($parts.Count -lt 4) {
        return @{ Target = "unknown"; Scenario = $baseName }
    }

    $target = $parts[0]
    $withoutTarget = $parts[1..($parts.Count - 1)] -join "-"

    foreach ($scenario in $knownScenarios) {
        if ($withoutTarget -like "$scenario-*") {
            return @{ Target = $target; Scenario = $scenario }
        }
    }

    $scenarioParts = $parts[1..($parts.Count - 3)]
    return @{ Target = $target; Scenario = ($scenarioParts -join "-") }
}

function Read-K6Rows {
    param([string]$ExperimentDirectory)

    $k6Directory = Join-Path $ExperimentDirectory "k6"
    if (-not (Test-Path $k6Directory)) {
        return @()
    }

    $rows = @()
    foreach ($file in Get-ChildItem -Path $k6Directory -Filter "*.json" -File | Sort-Object Name) {
        $summary = Read-JsonFile -Path $file.FullName
        if ($null -eq $summary) {
            continue
        }

        $identity = Get-K6Identity -FileName $file.Name
        $checkTotals = Get-CheckTotals -RootGroup $summary.root_group
        $checksPasses = Get-MetricNumber -Metrics $summary.metrics -MetricName "checks" -PropertyName "passes"
        $checksFails = Get-MetricNumber -Metrics $summary.metrics -MetricName "checks" -PropertyName "fails"
        if ($null -ne $checksPasses) {
            $checkTotals.Passes = [int]$checksPasses
        }
        if ($null -ne $checksFails) {
            $checkTotals.Fails = [int]$checksFails
        }

        $rows += [pscustomobject]@{
            target = $identity.Target
            scenario = $identity.Scenario
            file = $file.Name
            http_reqs = Get-MetricNumber -Metrics $summary.metrics -MetricName "http_reqs" -PropertyName "count"
            http_req_rate = Get-MetricNumber -Metrics $summary.metrics -MetricName "http_reqs" -PropertyName "rate"
            http_req_failed_rate = Get-MetricNumber -Metrics $summary.metrics -MetricName "http_req_failed" -PropertyName "value"
            http_req_duration_avg_ms = Get-MetricNumber -Metrics $summary.metrics -MetricName "http_req_duration" -PropertyName "avg"
            http_req_duration_med_ms = Get-MetricNumber -Metrics $summary.metrics -MetricName "http_req_duration" -PropertyName "med"
            http_req_duration_p90_ms = Get-MetricNumber -Metrics $summary.metrics -MetricName "http_req_duration" -PropertyName "p(90)"
            http_req_duration_p95_ms = Get-MetricNumber -Metrics $summary.metrics -MetricName "http_req_duration" -PropertyName "p(95)"
            http_req_duration_max_ms = Get-MetricNumber -Metrics $summary.metrics -MetricName "http_req_duration" -PropertyName "max"
            iterations = Get-MetricNumber -Metrics $summary.metrics -MetricName "iterations" -PropertyName "count"
            iteration_rate = Get-MetricNumber -Metrics $summary.metrics -MetricName "iterations" -PropertyName "rate"
            check_passes = $checkTotals.Passes
            check_fails = $checkTotals.Fails
            check_rate = Get-MetricNumber -Metrics $summary.metrics -MetricName "checks" -PropertyName "value"
            data_received_bytes = Get-MetricNumber -Metrics $summary.metrics -MetricName "data_received" -PropertyName "count"
            data_sent_bytes = Get-MetricNumber -Metrics $summary.metrics -MetricName "data_sent" -PropertyName "count"
        }
    }

    return $rows
}

function Get-PrometheusValue {
    param([object]$Query)

    if ($null -eq $Query -or $null -eq $Query.result -or $Query.result.Count -eq 0) {
        return $null
    }

    $values = @()
    foreach ($result in @($Query.result)) {
        if ($null -eq $result.value -or $result.value.Count -lt 2) {
            continue
        }

        $number = Get-Number $result.value[1]
        if ($null -ne $number) {
            $values += $number
        }
    }

    if ($values.Count -eq 0) {
        return $null
    }

    if ($Query.name -eq "targets_up") {
        return ($values | Measure-Object -Minimum).Minimum
    }

    return ($values | Measure-Object -Sum).Sum
}

function Read-MetricsMap {
    param([string]$Path)

    $snapshot = Read-JsonFile -Path $Path
    $map = @{}
    if ($null -eq $snapshot -or $null -eq $snapshot.queries) {
        return $map
    }

    foreach ($query in $snapshot.queries) {
        $map[$query.name] = @{
            Query = $query.query
            Value = Get-PrometheusValue -Query $query
        }
    }

    return $map
}

function Read-MetricsRows {
    param([string]$ExperimentDirectory)

    $beforePath = Join-Path $ExperimentDirectory "metrics-before.json"
    $afterPath = Join-Path $ExperimentDirectory "metrics-after.json"
    if (-not (Test-Path $beforePath) -and -not (Test-Path $afterPath)) {
        return @()
    }

    $before = Read-MetricsMap -Path $beforePath
    $after = Read-MetricsMap -Path $afterPath
    $names = @($before.Keys + $after.Keys | Sort-Object -Unique)
    $rows = @()

    foreach ($name in $names) {
        $beforeValue = if ($before.ContainsKey($name)) { $before[$name].Value } else { $null }
        $afterValue = if ($after.ContainsKey($name)) { $after[$name].Value } else { $null }
        $delta = if ($null -ne $beforeValue -and $null -ne $afterValue) { $afterValue - $beforeValue } else { $null }
        $query = if ($after.ContainsKey($name)) { $after[$name].Query } elseif ($before.ContainsKey($name)) { $before[$name].Query } else { "" }

        $rows += [pscustomobject]@{
            metric = $name
            before = $beforeValue
            after = $afterValue
            delta = $delta
            query = $query
        }
    }

    return $rows
}

function New-ComparisonRows {
    param([object[]]$K6Rows)

    $rows = @()
    foreach ($group in ($K6Rows | Group-Object scenario)) {
        $java = $group.Group | Where-Object { $_.target -eq "java" -or $_.target -eq "Java" } | Select-Object -First 1
        $go = $group.Group | Where-Object { $_.target -eq "go" -or $_.target -eq "Go" } | Select-Object -First 1
        if ($null -eq $java -or $null -eq $go) {
            continue
        }

        $p95Difference = if ($null -ne $java.http_req_duration_p95_ms -and $null -ne $go.http_req_duration_p95_ms) {
            $go.http_req_duration_p95_ms - $java.http_req_duration_p95_ms
        } else {
            $null
        }
        $p95Ratio = if ($null -ne $java.http_req_duration_p95_ms -and $java.http_req_duration_p95_ms -ne 0 -and $null -ne $go.http_req_duration_p95_ms) {
            $go.http_req_duration_p95_ms / $java.http_req_duration_p95_ms
        } else {
            $null
        }
        $rateDifference = if ($null -ne $java.http_req_rate -and $null -ne $go.http_req_rate) {
            $go.http_req_rate - $java.http_req_rate
        } else {
            $null
        }
        $rateRatio = if ($null -ne $java.http_req_rate -and $java.http_req_rate -ne 0 -and $null -ne $go.http_req_rate) {
            $go.http_req_rate / $java.http_req_rate
        } else {
            $null
        }

        $rows += [pscustomobject]@{
            scenario = $group.Name
            java_p95_ms = $java.http_req_duration_p95_ms
            go_p95_ms = $go.http_req_duration_p95_ms
            go_minus_java_p95_ms = $p95Difference
            go_to_java_p95_ratio = $p95Ratio
            java_req_rate = $java.http_req_rate
            go_req_rate = $go.http_req_rate
            go_minus_java_req_rate = $rateDifference
            go_to_java_req_rate_ratio = $rateRatio
        }
    }

    return $rows
}

function Add-MarkdownTable {
    param(
        [System.Collections.Generic.List[string]]$Lines,
        [string[]]$Headers,
        [object[]]$Rows,
        [scriptblock]$ProjectRow
    )

    if ($Rows.Count -eq 0) {
        $Lines.Add("No data available.")
        $Lines.Add("")
        return
    }

    $Lines.Add("| " + ($Headers -join " | ") + " |")
    $Lines.Add("| " + (($Headers | ForEach-Object { "---" }) -join " | ") + " |")
    foreach ($row in $Rows) {
        $values = & $ProjectRow $row
        $Lines.Add("| " + (($values | ForEach-Object { (Format-Cell $_).Replace("|", "\|") }) -join " | ") + " |")
    }
    $Lines.Add("")
}

function Write-MarkdownSummary {
    param(
        [string]$Path,
        [object]$ExperimentSummary,
        [object[]]$K6Rows,
        [object[]]$MetricRows,
        [object[]]$ComparisonRows
    )

    $lines = [System.Collections.Generic.List[string]]::new()
    $experimentId = if ($null -ne $ExperimentSummary) { $ExperimentSummary.experimentId } else { Split-Path -Leaf $experimentDirectory }

    $lines.Add("# Experiment Results")
    $lines.Add("")
    $lines.Add(("- Experiment: {0}" -f $experimentId))
    if ($null -ne $ExperimentSummary) {
        $lines.Add(("- Started: {0}" -f $ExperimentSummary.startedAt))
        $lines.Add(("- Finished: {0}" -f $ExperimentSummary.finishedAt))
        $lines.Add(("- Target: {0}" -f $ExperimentSummary.target))
        $lines.Add(("- Scenarios: {0}" -f (@($ExperimentSummary.scenarios) -join ", ")))
        $lines.Add(("- Seed: {0} users, {1} merchants, {2} transactions" -f $ExperimentSummary.seed.users, $ExperimentSummary.seed.merchants, $ExperimentSummary.seed.transactions))
        $lines.Add(("- k6: {0}, runner {1}" -f $ExperimentSummary.k6.duration, $ExperimentSummary.k6.runner))
    }
    $lines.Add("")

    $lines.Add("## k6 Summary")
    $lines.Add("")
    Add-MarkdownTable `
        -Lines $lines `
        -Headers @("Target", "Scenario", "Requests", "Req/s", "Failure %", "Avg ms", "P95 ms", "Checks %") `
        -Rows ($K6Rows | Sort-Object scenario, target) `
        -ProjectRow {
            param($row)
            @(
                $row.target,
                $row.scenario,
                $row.http_reqs,
                $row.http_req_rate,
                $(if ($null -ne $row.http_req_failed_rate) { $row.http_req_failed_rate * 100 } else { $null }),
                $row.http_req_duration_avg_ms,
                $row.http_req_duration_p95_ms,
                $(if ($null -ne $row.check_rate) { $row.check_rate * 100 } else { $null })
            )
        }

    $lines.Add("## Java vs Go")
    $lines.Add("")
    Add-MarkdownTable `
        -Lines $lines `
        -Headers @("Scenario", "Java P95 ms", "Go P95 ms", "Go - Java P95", "Go/Java P95", "Java req/s", "Go req/s", "Go/Java req/s") `
        -Rows ($ComparisonRows | Sort-Object scenario) `
        -ProjectRow {
            param($row)
            @(
                $row.scenario,
                $row.java_p95_ms,
                $row.go_p95_ms,
                $row.go_minus_java_p95_ms,
                $row.go_to_java_p95_ratio,
                $row.java_req_rate,
                $row.go_req_rate,
                $row.go_to_java_req_rate_ratio
            )
        }

    $lines.Add("## Prometheus Delta")
    $lines.Add("")
    $metricRowsForMarkdown = $MetricRows
    if (-not $IncludeRawMetricNames) {
        $metricRowsForMarkdown = $MetricRows | Where-Object {
            $_.metric -in @(
                "java_request_count",
                "java_request_rate_1m",
                "java_p95_latency_1m",
                "go_request_count",
                "go_request_rate_1m",
                "go_p95_latency_1m",
                "java_jvm_memory_used",
                "go_goroutines"
            )
        }
    }
    Add-MarkdownTable `
        -Lines $lines `
        -Headers @("Metric", "Before", "After", "Delta") `
        -Rows ($metricRowsForMarkdown | Sort-Object metric) `
        -ProjectRow {
            param($row)
            @($row.metric, $row.before, $row.after, $row.delta)
        }

    $lines.Add("## Notes")
    $lines.Add("")
    $lines.Add("- k6 latency values are in milliseconds.")
    $lines.Add("- Prometheus latency values are in seconds because they come from PromQL histogram queries.")
    $lines.Add("- Use the CSV files next to this Markdown file for charts and spreadsheet tables.")
    $lines.Add("")

    $lines | Set-Content -Encoding UTF8 -Path $Path
}

$experimentDirectory = Resolve-ExperimentDirectory -Path $ExperimentPath
if ([string]::IsNullOrWhiteSpace($OutputDir)) {
    $OutputDir = $experimentDirectory
}
New-Item -ItemType Directory -Force -Path $OutputDir | Out-Null

$summaryPath = Join-Path $experimentDirectory "experiment-summary.json"
$experimentSummary = Read-JsonFile -Path $summaryPath
$k6Rows = @(Read-K6Rows -ExperimentDirectory $experimentDirectory)
$metricRows = @(Read-MetricsRows -ExperimentDirectory $experimentDirectory)
$comparisonRows = @(New-ComparisonRows -K6Rows $k6Rows)

$k6CsvPath = Join-Path $OutputDir "k6-summary.csv"
$metricsCsvPath = Join-Path $OutputDir "metrics-summary.csv"
$comparisonCsvPath = Join-Path $OutputDir "java-go-comparison.csv"
$markdownPath = Join-Path $OutputDir "results-summary.md"

$k6Rows | Export-Csv -NoTypeInformation -Encoding UTF8 -Path $k6CsvPath
$metricRows | Export-Csv -NoTypeInformation -Encoding UTF8 -Path $metricsCsvPath
$comparisonRows | Export-Csv -NoTypeInformation -Encoding UTF8 -Path $comparisonCsvPath
Write-MarkdownSummary -Path $markdownPath -ExperimentSummary $experimentSummary -K6Rows $k6Rows -MetricRows $metricRows -ComparisonRows $comparisonRows

Write-Step "Experiment: $experimentDirectory"
Write-Step "k6 rows: $($k6Rows.Count)"
Write-Step "metric rows: $($metricRows.Count)"
Write-Step "comparison rows: $($comparisonRows.Count)"
Write-Step "Wrote $k6CsvPath"
Write-Step "Wrote $metricsCsvPath"
Write-Step "Wrote $comparisonCsvPath"
Write-Step "Wrote $markdownPath"
