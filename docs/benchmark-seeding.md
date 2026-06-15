# Benchmark Seeding

The benchmark seed tool creates repeatable data for both implementations so Java and Go can be tested with the same database shape.

Default size:

- 10,000 generated benchmark customers
- 2 accounts per generated customer
- 100 total merchants
- 100,000 total ledger transaction rows

Start Docker first:

```powershell
docker compose up --build
```

Seed both databases:

```powershell
.\scripts\seed-benchmark-data.ps1
```

If Docker is running on alternate ports:

```powershell
.\scripts\seed-benchmark-data.ps1 -PostgresPort 5434
```

Use a smaller dataset for quick local checks:

```powershell
.\scripts\seed-benchmark-data.ps1 -Users 100 -AccountsPerUser 2 -Merchants 20 -Transactions 1000 -PostgresPort 5434
```

By default, the script resets both banking databases before seeding. Use `-Append` only when you intentionally want to add data without truncating existing rows.

Known login users are always recreated:

- `admin@example.com` / `password123`
- `customer@example.com` / `password123`
- `customer2@example.com` / `password123`

Generated benchmark users use:

- email pattern: `bench000001@example.com`
- password: `password123`

The generator creates users, accounts, merchants, ledger transactions, transfers, purchases, fraud checks, and audit logs. IDs and UUID references are deterministic, so repeated reset-and-seed runs produce the same shape in both databases.
