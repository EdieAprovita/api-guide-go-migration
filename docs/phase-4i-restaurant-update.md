# Fase 4I — actualización administrativa de restaurantes

## Completado

- `PUT /api/v1/restaurants/{id}` en Go.
- Autenticación Bearer/cookie y autorización estricta `role=admin`.
- Patch parcial con preservación de autor, reviews, contadores y timestamps.
- Validación estricta de campos, GeoJSON, presupuesto, rating, `null` y campos desconocidos.
- Conflictos de índice traducidos a `409`.
- Contrato en `docs/contract/restaurant-update.md`.

## Verificado

- Suite Go, `go vet`, build, formato y `git diff --check`.
- MongoDB temporal vía HTTP: update `200`, read-after-write, no-admin `403` y payload spoofing `400`.

## Pendiente

- Migrar `DELETE /api/v1/restaurants/{id}`.
- Resolver geocoding y validarlo contra el comportamiento de Node.
- Ejecutar paridad Node/Go en staging antes de mover escrituras.
