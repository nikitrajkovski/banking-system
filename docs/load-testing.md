# k6 Load Testing

The k6 scripts run the same workload against the Java and Go APIs.

Prerequisites:

- Docker stack running
- benchmark data seeded
- k6 installed and available on `PATH`, or Docker available for the `grafana/k6` runner

Start the apps:

```powershell
docker compose up --build
```

Seed benchmark data:

```powershell
.\scripts\seed-benchmark-data.ps1
```

Run the mixed normal-day scenario against both apps:

```powershell
.\scripts\run-k6-tests.ps1 -Scenario normal-day -Target Both
```

If Docker is using alternate API ports:

```powershell
.\scripts\run-k6-tests.ps1 `
  -Scenario normal-day `
  -Target Both `
  -JavaBaseUrl "http://localhost:18080/api/v1" `
  -GoBaseUrl "http://localhost:18081/api/v1"
```

The runner uses local `k6` when available. If k6 is not installed, it falls back to Docker:

```powershell
.\scripts\run-k6-tests.ps1 -Scenario auth-read -Target Go -Runner Docker
```

Available scenarios:

- `auth-read`: login, profile, account, balance, statement, transaction list
- `money-movement`: login, deposit, withdrawal, transfer
- `purchases`: login, merchant list, purchase
- `fraud-spike`: login, fraud-threshold deposit
- `admin-reads`: admin stats, audit logs, fraud checks
- `normal-day`: mixed customer reads, money movement, purchases, fraud, and admin reads

Examples:

```powershell
.\scripts\run-k6-tests.ps1 -Scenario auth-read -Target Java -Duration "3m" -Vus 25
.\scripts\run-k6-tests.ps1 -Scenario money-movement -Target Go -Duration "2m" -Vus 10
.\scripts\run-k6-tests.ps1 -Scenario normal-day -Target Both -UserPoolSize 1000 -Duration "5m"
```

If you used the quick benchmark seed from `docs/benchmark-seeding.md`, keep the load-test pool values aligned with it:

```powershell
.\scripts\run-k6-tests.ps1 -Scenario normal-day -Target Both -UserPoolSize 100 -MerchantCount 20
```

For the mixed `normal-day` scenario, tune each traffic class separately:

```powershell
.\scripts\run-k6-tests.ps1 `
  -Scenario normal-day `
  -Target Both `
  -Duration "5m" `
  -ReadVus 30 `
  -MoneyVus 10 `
  -PurchaseVus 15 `
  -FraudVus 2 `
  -AdminVus 2
```

The wrapper exports JSON summaries under `load-test-results/k6`, which is intentionally ignored by Git.

For repeatable thesis runs that also seed data and capture Prometheus snapshots, use:

```powershell
.\scripts\run-performance-experiment.ps1
```

For fair comparison:

1. Reset and seed both databases before a test run.
2. Run the same scenario once for Java and once for Go.
3. Keep `UserPoolSize`, `AccountsPerUser`, `MerchantCount`, duration, and VU settings identical.
4. Record p95 latency, request rate, error rate, and checks pass rate.
