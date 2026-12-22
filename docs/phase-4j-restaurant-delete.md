# Fase 4J — eliminación administrativa de restaurantes

## Completado

- `DELETE /api/v1/restaurants/{id}` en Go.
- Autenticación Bearer/cookie y autorización estricta `role=admin`.
- Validación de ObjectId, usuario activo y existencia del restaurante.
- Mapeo determinista 400/401/403/404/500.
- Contrato en `docs/contract/restaurant-delete.md`.

## Verificado

- Suite Go, `go vet`, build, formato y `git diff --check`.
- MongoDB temporal vía HTTP: no-admin `403`, borrado `200`, read-after-delete `404` y segundo borrado `404`.

## Pendiente

- Resolver geocoding del write de restaurantes.
- Migrar el siguiente dominio (posts) después de cerrar sus contratos de autor, likes y comments.
- Ejecutar paridad Node/Go en staging, canary y rollback.
