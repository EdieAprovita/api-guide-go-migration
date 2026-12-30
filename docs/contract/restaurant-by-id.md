# Contrato: ficha pública de restaurante

`GET /api/v1/restaurants/{id}` es público y no requiere Bearer.

| Caso | Status | Cuerpo/headers |
| --- | ---: | --- |
| ObjectId válido y documento presente | 200 | `{success:true,message,data}` y `ETag` |
| `If-None-Match` coincide | 304 | sin cuerpo, mismo `ETag` |
| ObjectId ausente o inválido | 400 | `{success:false,message}` |
| Documento inexistente | 404 | `{success:false,message}` |
| PostgreSQL no disponible | 500 | `{success:false,message}` |

La forma de `data` conserva el forma de respuesta HTTP: `_id`,
`restaurantName`, `address`, `location`, `author`, `contact`, `cuisine`,
`rating`, `reviews`, `numReviews`, `createdAt` y `updatedAt` cuando existan.

La matriz reproducible está en
[`restaurant-by-id-cases.json`](restaurant-by-id-cases.json). Los casos con
PostgreSQL/Redis reales aún deben ejecutarse contra Node y Go en staging.
