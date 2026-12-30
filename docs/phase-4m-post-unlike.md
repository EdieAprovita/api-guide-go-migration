# Fase 4M — unlike de posts

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Entregado

- `POST /api/v1/posts/unlike/{id}` protegido con Bearer/cookie JWT.
- Validación de ObjectId, autenticación y estado activo/no eliminado del usuario.
- Eliminación Mongo atómica mediante `$pull` filtrado por usuario.
- Respuestas deterministas `200`, `400`, `401`, `404` y `500`.
- Tests focalizados de JWT, cookie, usuario inactivo, método, ID inválido, post ausente, voto ausente y dependencia.

## Verificación

- `go test -count=1 ./...`
- `go vet ./...`
- `go build -buildvcs=false ./...`
- `gofmt` y `git diff --check`
- MongoDB temporal: creación 201, like 200, unlike 200, segundo unlike 404 y lectura posterior 200 con `likes: []`.

## Siguiente fase

Implementar `POST /api/v1/posts/comment/{id}` con validación estricta del texto y metadatos, autoría derivada del JWT y comentario persistido atómicamente.
