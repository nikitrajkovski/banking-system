# Performance Experiments

Use the experiment runner to execute repeatable comparison runs for the Java and Go implementations. It combines the existing benchmark seed script, k6 runner, and Prometheus metric snapshots.

Default local run:

```powershell
.\scripts\run-performance-experiment.ps1
```

This waits for both APIs and Prometheus, resets and seeds both databases, runs the `normal-day` k6 scenario against both APIs, and writes all output under:

```text
load-test-results/experiments/<experiment-id>
```

The output directory contains:

- `experiment-summary.json`: parameters, URLs, seed size, k6 settings, and output paths
- `k6/*.json`: k6 summary exports from the scenario runner
- `metrics-before.json`: Prometheus query snapshot before k6
- `metrics-after.json`: Prometheus query snapshot after k6

If Docker is not already running:

```powershell
.\scripts\run-performance-experiment.ps1 -StartStack -BuildStack
```

If your local ports are shifted:

```powershell
.\scripts\run-performance-experiment.ps1 `
  -PostgresPort 5434 `
  -JavaPort 18080 `
  -GoPort 18081 `
  -PrometheusPort 19090
```

Run a quick smoke-sized experiment:

```powershell
.\scripts\run-performance-experiment.ps1 `
  -ExperimentName quick-auth `
  -Scenarios auth-read `
  -Users 100 `
  -Merchants 20 `
  -Transactions 1000 `
  -Duration "30s" `
  -Vus 2 `
  -Runner Docker
```

Run multiple thesis scenarios:

```powershell
.\scripts\run-performance-experiment.ps1 `
  -ExperimentName thesis-baseline `
  -Scenarios auth-read,money-movement,purchases,admin-reads,normal-day `
  -Users 1000 `
  -Merchants 100 `
  -Transactions 10000 `
  -Duration "3m" `
  -Runner Docker
```

Useful switches:

- `-SkipSeed`: use the data already in the databases
- `-AppendSeed`: seed without truncating existing rows
- `-SkipK6`: capture only environment and metrics snapshots
- `-SkipMetrics`: run seed and k6 without Prometheus snapshots
- `-Target Java` or `-Target Go`: test one implementation instead of both

For a fair thesis comparison, keep seed size, scenario duration, VU counts, and think time identical between Java and Go.
