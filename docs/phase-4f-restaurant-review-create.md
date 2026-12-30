# Fase 4F — creación de reviews de restaurante

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Completado

- `POST /api/v1/restaurants/{restaurantId}/reviews` en Go.
- JWT Bearer/cookie, usuario activo y restaurante existente.
- Validación estricta de body, rating, texto, arrays, fecha no futura y límite de 2 KiB.
- Autoría derivada del JWT y campos `entityType`, `entity` y alias legacy `restaurant` derivados del path.
- Índice parcial único autor/restaurante compatible con MongoDB.
- 409 determinista para review duplicada.
- Invalidación de caché best-effort tras crear.
- Contrato en `docs/contract/restaurant-review-create.md`.

## Verificado

- Tests Go focalizados y suite completa.
- `go vet`, `go build`, `gofmt` y `git diff --check`.
- MongoDB temporal por HTTP: registro/login, restaurante 201, review 201, duplicado 409 y lectura pública 200.
- Se corrigió el índice durante la prueba real: MongoDB no admite `$ne: null` en esa expresión parcial; se usa `$exists` en los tres campos.

## Pendiente

- Comparar Node/Go en staging con Redis/Mongo reales.
- Mantener Node como escritor principal hasta aprobar canary, read-after-write, backup, rollback y observabilidad.
- Siguiente slice: `PUT /api/v1/reviews/:id`; después `DELETE /api/v1/reviews/:id`.
