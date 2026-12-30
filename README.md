# API Guide Go — PostgreSQL

API Guide implemented in Go with PostgreSQL/PostGIS as its only database. A fresh installation creates an empty schema; it does not import an earlier database or seed production catalog data. The public `/api/v1` routes and 24-character hexadecimal IDs remain in place.

## Requirements

- Go version from `go.mod`.
- PostgreSQL with PostGIS available.
- Node.js 20 and Ruby 3 for the complete local verification script.

## Fresh local database

Create an empty PostgreSQL database, set its URL, apply the versioned schema, then start the API:

```sh
export POSTGRES_URL='postgres://postgres@127.0.0.1:5432/api_guide?sslmode=disable'
go run ./cmd/migrate-postgres
go run ./cmd/api
```

The first command applies the embedded migrations and required PostGIS extension. The API requires `POSTGRES_URL`; it does not connect to or select another database. The schema starts empty. Users can register through the API; catalog content must be created through the supported API or an explicitly managed PostgreSQL seed.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `POSTGRES_URL` | required | PostgreSQL connection URL. |
| `POSTGRES_TIMEOUT` | `5s` | Connection timeout. |
| `PORT` | `8080` | HTTP port, from 1 through 65535. |
| `JWT_SECRET` | empty | HS256 access token secret. |
| `JWT_REFRESH_SECRET` | empty | Must differ from `JWT_SECRET`; enables refresh-token flows backed by Redis. |
| `JWT_ISSUER` | `vegan-guide-api` | JWT issuer. |
| `JWT_AUDIENCE` | `vegan-guide-client` | JWT audience. |
| `JWT_ACCESS_TTL` | `15m` | Access-token lifetime. |
| `JWT_REFRESH_TTL` | `168h` | Refresh-token lifetime. |
| `REDIS_ADDR` | `127.0.0.1:6379` | Optional Redis address for refresh tokens and cache operations. |
| `REDIS_PASSWORD` | empty | Redis password. |
| `REDIS_DB` | `0` | Redis logical database. |
| `GOOGLE_MAPS_API_KEY` | empty | Optional best-effort geocoding key. |
| `CORS_ORIGINS` | localhost origins | Comma-separated CORS allowlist. |
| `READ_CACHE_ENABLED` | `false` | Enables Redis read-through caching. |
| `REQUIRE_HTTPS` | `false` | Rejects requests that do not use HTTPS. |
| `SECURE_COOKIES` | `false` | Marks cookies Secure; required with HTTPS enforcement. |
| `TRUST_PROXY_HEADERS` | `false` | Trusts forwarded headers only behind a trusted proxy. |
| `MAX_BODY_BYTES` | `10485760` | Maximum HTTP request body size. |
| `RATE_LIMIT_MAX` | `100` | Local per-process request limit. |
| `RATE_LIMIT_WINDOW` | `15m` | Rate-limit window. |
| `RESET_SMTP_ADDR` | empty | Optional SMTP endpoint for password recovery. |
| `RESET_SMTP_FROM` | `no-reply@localhost` | Password-recovery sender. |
| `SHUTDOWN_TIMEOUT` | `10s` | Graceful HTTP shutdown timeout. |

The rate limiter is local to one process. Multi-replica deployments need a shared limiter before treating it as a global limit.

## Health and API documentation

```sh
curl -i http://localhost:8080/health
curl -i http://localhost:8080/health/ready
curl -i http://localhost:8080/health/deep
curl -i http://localhost:8080/api-docs/openapi.yaml
```

`/health/ready` and `/health/deep` check PostgreSQL. `/health/deep` also reports Redis when the API is configured to use it. OpenAPI is embedded in the API binary.

## Verification

```sh
sh scripts/verify-local.sh
go test -race ./...
PGHOST=127.0.0.1 PGPORT=55439 PGUSER=postgres sh scripts/postgres-p0-check.sh
PGHOST=127.0.0.1 PGPORT=55439 PGUSER=postgres sh scripts/postgres-p1-check.sh
PGHOST=127.0.0.1 PGPORT=55439 PGUSER=postgres sh scripts/postgres-p3-check.sh
```

The PostgreSQL runners create and drop random databases. Point them only at a disposable local PostgreSQL/PostGIS instance. CI runs the schema, migration and repository integration checks against temporary services.

## API contracts

- [Embedded OpenAPI](internal/httpapi/openapi.yaml)
- [Contract fixtures](docs/contract/)
- [PostgreSQL architecture](docs/architecture.md)
- [Fresh database guide](docs/guia-migracion-postgresql.md)
- [Migration status](docs/migration-status.md)
