# API Guide Go Migration

Base incremental migration project for the API Guide TypeScript service.

## Estado

La Fase 1 contiene únicamente el piloto de lectura `GET
/api/v1/restaurants/{id}`. Node sigue siendo la implementación de referencia y
MongoDB sigue siendo la fuente de verdad.

## Ejecutar

```sh
go mod tidy
go run ./cmd/api
```

Variables mínimas: `PORT`, `MONGODB_URI` y `MONGODB_DATABASE`. Los checks están
en [`docs/implementation-checks.md`](docs/implementation-checks.md) y las fases
en [`docs/migration-phases.md`](docs/migration-phases.md).
