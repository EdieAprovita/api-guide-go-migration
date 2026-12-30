# Fase 4O — actualización de posts

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Entregado

- `PUT /api/v1/posts/{id}` protegido con Bearer/cookie JWT.
- Ownership derivado del JWT y validado contra el autor persistido.
- Payload parcial estricto para `text`, `name` y `avatar`.
- Campos omitidos preservados; `likes` y `comments` no se modifican.
- Actualización Mongo atómica con timestamps.
- Respuestas deterministas `200`, `400`, `401`, `403`, `404` y `500`.
- Tests focalizados de ownership, cookie, payload, usuario inactivo, método e IDs.

## Verificación

- `go test -count=1 ./...`
- `go vet ./...`
- `go build -buildvcs=false ./...`
- `gofmt` y diff check del código
- MongoDB temporal: actualización `200`, preservación de `name`, usuario ajeno `403` y lectura posterior `200`.

## Siguiente fase

Implementar `DELETE /api/v1/posts/{id}` con ownership derivado del JWT, borrado atómico y confirmación de lectura `404`.
