# Docker Setup

This setup runs both implementations against the same PostgreSQL container with separate but identical databases:

- Java API: `http://localhost:8080`
- Go API: `http://localhost:8081`
- PostgreSQL: `localhost:5433`
- Java database: `banking-system-java`
- Go database: `banking-system-go`

Start everything:

```powershell
docker compose up --build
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
