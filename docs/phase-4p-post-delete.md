# Fase 4P — eliminación de posts

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Entregado

- `DELETE /api/v1/posts/{id}` protegido con Bearer/cookie JWT.
- Ownership derivado del JWT y validado contra el autor persistido.
- Borrado Mongo atómico por `_id` y `username`.
- Respuestas deterministas `200`, `400`, `401`, `403`, `404` y `500`.
- Tests focalizados de ownership, cookie, usuario inactivo, método e IDs.

## Verificación

- `go test -count=1 ./...`
- `go vet ./...`
- `go build -buildvcs=false ./...`
- `gofmt` y diff check del código
- MongoDB temporal: propietario ajeno `403`, eliminación propia `200` y lectura posterior `404`.

## Siguiente fase

Cerrar la paridad de escrituras de posts, revisar datos legacy y preparar la matriz Node/Go de staging antes de habilitar tráfico Go.
