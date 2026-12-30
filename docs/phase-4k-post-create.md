# Fase 4K — creación de posts

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Entregado

- `POST /api/v1/posts` protegido con Bearer/cookie JWT.
- Autoría derivada del `sub` del JWT; el `username` del body legado se ignora.
- Validación estricta de `text`, `name` y `avatar`, incluyendo límites Unicode, `null`, JSON inválido y campos desconocidos.
- Comprobación de usuario existente, activo y no eliminado.
- Repositorio Mongo con `_id`, timestamps, `likes` y `comments` inicializados.
- Respuestas deterministas `201`, `400`, `401`, `404`, `501` y `500`.
- Tests focalizados de handler, cookie/Bearer, seguridad de autoría, payload y error de dependencia.

## Verificación

- `go test -count=1 ./...`
- `go vet ./...`
- `go build -buildvcs=false ./...`
- `gofmt` y `git diff --check`
- Verificado con MongoDB temporal: registro 201, login 200, creación 201, lectura posterior 200, `username` spoofed ignorado y campo desconocido rechazado con 400.
- Pendiente: comparación Node/Go en staging.

## Siguiente fase

Implementar los writes de posts en orden: like, unlike, comentario y después update/delete. Mantener Node como único escritor durante coexistencia; no habilitar tráfico Go hasta contar con paridad, backup y rollback aprobados.
