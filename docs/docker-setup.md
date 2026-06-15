# Docker Setup

This setup runs both implementations against the same PostgreSQL container with separate but identical databases:

- Java API: `http://localhost:8080`
- Go API: `http://localhost:8081`
- PostgreSQL: `localhost:5433` by default
- Prometheus: `http://localhost:9090`
- Java database: `banking-system-java`
- Go database: `banking-system-go`

Start everything:

```powershell
docker compose up --build
```

If `5433` is already in use, choose another host port:

```powershell
$env:POSTGRES_HOST_PORT = "5434"
docker compose up --build
```

If the API ports are already in use, choose alternate host ports:

```powershell
$env:JAVA_HOST_PORT = "18080"
$env:GO_HOST_PORT = "18081"
docker compose up --build
.\scripts\smoke-test.ps1 -JavaBaseUrl "http://localhost:18080/api/v1" -GoBaseUrl "http://localhost:18081/api/v1"
```

Run the API smoke test from another terminal:

```powershell
.\scripts\smoke-test.ps1
```

Reset the databases and re-run the init seed:

```powershell
docker compose down -v
docker compose up --build
```

Seed users exist in both databases:

- `admin@example.com` / `password123`
- `customer@example.com` / `password123`
- `customer2@example.com` / `password123`

The SQL initializer creates matching tables, indexes, seed users, seed accounts, seed merchants, and initial ledger rows for both apps. This is the baseline for manual API checks and later benchmark data generation.

The smoke test logs in to both APIs, checks the current user, reads account data, creates a deposit, withdrawal, transfer, purchase, fraud-triggering deposit, and then verifies admin stats, audit logs, and fraud checks.

In Docker, the Go app runs with `DATABASE_AUTO_MIGRATE=false` because the shared SQL initializer owns the schema. Local Go development still auto-migrates by default.
