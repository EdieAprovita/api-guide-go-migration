# Contrato: actualización administrativa de restaurante

`PUT /api/v1/restaurants/{id}` requiere access token Bearer/cookie `jwt` con `role: "admin"`.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Patch válido | 200 | `{success:true,message,data}` |
| Token ausente/inválido | 401 | No se modifica el restaurante |
| Usuario inexistente | 404 | No se modifica el restaurante |
| Usuario inactivo/eliminado | 401 | No se modifica el restaurante |
| Role distinto de admin | 403 | No se modifica el restaurante |
| ID inválido | 400 | No se modifica el restaurante |
| Restaurante inexistente | 404 | No se modifica el restaurante |
| Payload inválido/desconocido | 400 | No se modifica el restaurante |
| Nombre duplicado | 409 | No se modifica el restaurante |
| Error de PostgreSQL | 500 | No se expone el detalle interno |

El patch permite `restaurantName`, `address`, `location`, `contact`, `cuisine`, `budget` y `rating`. Preserva `author`, `reviews`, `numReviews`, `createdAt` y los campos omitidos. La geocodificación externa no se ejecuta en esta slice; `location` debe venir validada como GeoJSON Point.
