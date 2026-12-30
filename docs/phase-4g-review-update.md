# Fase 4G — actualización de reviews

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Completado

- `PUT /api/v1/reviews/{id}` en Go.
- Ownership atómico por `_id` y `author` derivado del JWT.
- Patch parcial compatible con Express, incluyendo body vacío.
- Validación estricta de campos, tamaños, fecha no futura, `null`, campos desconocidos y JSON trailing.
- Mapeo determinista 400/401/403/404/500.
- `updatedAt` renovado y campos omitidos conservados.
- Invalidación Redis best-effort después del write.
- Contrato en `docs/contract/review-update.md`.

## Verificado

- Tests focalizados y suite Go completa.
- `go vet`, `go build`, formato y `git diff --check`.
- MongoDB temporal vía HTTP: creación, actualización 200, read-after-write, usuario no propietario 403 y payload inválido 400.

## Pendiente

- Comparar Node/Go en staging con MongoDB y Redis reales.
- Mantener Node como escritor principal hasta aprobar canary, rollback, backup y observabilidad.
- Siguiente slice: `DELETE /api/v1/reviews/:id`.
