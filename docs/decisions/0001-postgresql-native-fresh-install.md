# ADR-001: PostgreSQL-native fresh installation

## Status

Accepted

## Date

2026-12-29

## Context

The API needs a clean database target. The owner selected a fresh PostgreSQL installation and does not want an import of the previous database. Continuing to keep two repository families, store-selection flags, and a compatibility importer would add operational paths that the new installation will not use.

## Decision

- PostgreSQL/PostGIS is the only database used by the API.
- A fresh database is initialized with versioned PostgreSQL migrations and starts with no imported or fabricated catalog records.
- Existing `/api/v1` contracts and 24-character hexadecimal IDs are preserved.
- Redis remains an optional separate service for refresh tokens and cache features.

## Consequences

- `POSTGRES_URL` is mandatory; all domain repositories use the shared PostgreSQL pool.
- Database migrations are applied explicitly before starting the API.
- Database-specific ID formats are not part of domain model dependencies.
- Audit/import tooling and compatibility adapters for the prior database are removed.
- A production deployment still needs an environment-specific rollout and backup plan; this repository change does not deploy an external service.
