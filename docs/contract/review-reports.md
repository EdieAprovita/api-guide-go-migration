# Reportes y moderación de reseñas

## Reportar reseña

`POST /api/v1/reviews/{id}/reports` requiere JWT. El cuerpo acepta `reason` (`spam`, `harassment`, `fake` o `other`) y `details` opcional de hasta 1000 caracteres. Responde `201` al crear el reporte, `409` si la misma persona ya reportó esa reseña, `404` si la reseña no existe y `400` ante datos inválidos.

## Cola administrativa

`GET /api/v1/admin/review-reports?status=open&page=1&limit=20` requiere una cuenta administradora. `status` acepta `open`, `resolved` o `dismissed`; `limit` no puede exceder 100. La respuesta incluye datos y paginación.

`PATCH /api/v1/admin/review-reports/{reportId}` recibe `status` (`resolved` o `dismissed`) y una nota opcional de hasta 1000 caracteres. Cada resolución añade administrador, estado, nota y hora al historial del reporte.

Los índices únicos impiden duplicar reportes de una misma reseña por la misma persona. Los reportes de personas distintas se conservan por separado.
