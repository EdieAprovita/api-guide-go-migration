# `GET /api/v1/markets/`

## Estado

Implementado como lectura pública en Go, con y sin slash final para tolerar las
dos formas habituales del cliente.

## Contrato cubierto

- `200` con `{ success: true, message: "Markets fetched successfully", data }`.
- `404` ante fallo del servicio, conservando el comportamiento del controlador Express.
- Sin filtros ni paginación: Express usa `getAll()` para este endpoint.
- La colección se ordena por `createdAt` descendente en PostgreSQL para que el resultado sea determinista.

La comparación contra Node desplegado, incluyendo documentos legacy y headers,
sigue siendo un gate de staging.
