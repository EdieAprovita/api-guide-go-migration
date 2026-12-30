# Fase 4N — comentarios de posts

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Entregado

- `POST /api/v1/posts/comment/{id}` protegido con Bearer/cookie JWT.
- Validación estricta de `text`, `name`, `avatar`, `null`, límites Unicode y campos desconocidos.
- Autoría derivada del JWT; el servidor genera `_id` y `date` del comentario.
- Persistencia Mongo atómica con `$push` e inicialización de `comments` legacy nulo/ausente.
- Respuestas deterministas `201`, `400`, `401`, `404` y `500`.
- Tests focalizados de JWT, cookie, usuario inactivo, método, payload, post ausente y dependencia.

## Verificación

- `go test -count=1 ./...`
- `go vet ./...`
- `go build -buildvcs=false ./...`
- `gofmt` y `git diff --check`
- MongoDB temporal: creación 201, comentario 201 y lectura posterior 200 con autoría, fecha y texto persistidos.

## Siguiente fase

Implementar update/delete de posts con ownership derivado del JWT y payload parcial estricto.
