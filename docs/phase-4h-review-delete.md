# Fase 4H — eliminación de reviews

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Completado

- `DELETE /api/v1/reviews/{id}` en Go.
- Ownership derivado del JWT y filtro atómico `_id + author`.
- Validación de usuario activo y ObjectId.
- Mapeo determinista 400/401/403/404/500.
- Invalidación Redis best-effort tras el borrado.
- Contrato en `docs/contract/review-delete.md`.

## Verificado

- Tests focalizados y suite Go completa.
- `go vet`, `go build`, formato y `git diff --check`.
- MongoDB temporal vía HTTP: usuario no propietario `403`, borrado válido `200`, read-after-delete `404` y segundo borrado `404`.

## Pendiente

- Comparar Node/Go en staging con MongoDB y Redis reales.
- Mantener Node como escritor principal hasta aprobar canary, rollback, backup y observabilidad.
- Revisar las siguientes escrituras restantes y cerrar la matriz de staging.
