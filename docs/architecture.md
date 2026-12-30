# PostgreSQL-native architecture

The Go API uses PostgreSQL/PostGIS as its only database. `cmd/api` requires `POSTGRES_URL`, opens one `pgxpool`, and builds every repository against that pool. Redis remains optional for refresh tokens and read-through cache operations.

## Request path

```text
Client → net/http → HTTP handler → domain repository → PostgreSQL/PostGIS
```

`/health` checks the process. `/health/ready` and `/health/deep` check PostgreSQL; deep health reports Redis when configured. The API does not apply schema migrations during startup. Run `cmd/migrate-postgres` against a fresh database before starting the API.

## IDs and schema

API IDs remain 24-character hexadecimal strings. `internal/objectid` owns parsing, JSON encoding and secure random generation without a database-specific ID library. PostgreSQL stores these values as text and enforces relationships, uniqueness and domain constraints with foreign keys, indexes and checks.

Catalog identities use `catalog_items`; spatial catalog data uses PostGIS geography, while nested contact and profile data uses JSONB. Reviews, helpful votes, saved items, posts and moderation history use relational tables and transactions.

## Startup and shutdown

`internal/config` validates the required PostgreSQL URL and optional Redis, auth, HTTP and email settings. The API creates a shared PostgreSQL pool, drains HTTP on shutdown, then closes the pool. Schema changes remain an explicit, versioned migration command.

See [ADR-001](decisions/0001-postgresql-native-fresh-install.md) for the fresh-install decision and [migration status](migration-status.md) for verification evidence.
