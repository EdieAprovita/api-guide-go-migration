# Contrato: estadísticas públicas de reviews de restaurantes

`GET /api/v1/restaurants/{restaurantId}/reviews/stats` valida que el
restaurante exista y devuelve estadísticas agregadas de sus reviews.

| Caso | Status | Cuerpo/headers |
| --- | ---: | --- |
| ObjectId válido y restaurante existente | 200 | `{success:true,message,data}` con `totalReviews`, `averageRating` y `ratingDistribution` |
| ObjectId ausente o inválido | 400 | `{success:false,message}` |
| Restaurante inexistente | 404 | `{success:false,message}` |
| Dependencia Mongo no disponible | 500 | `{success:false,message}` |
| Método distinto de GET | 405 | `{success:false,message}` |
| Repositorio piloto no configurado | 501 | `{success:false,message}` |

`data.ratingDistribution` contiene las claves de rating `1` a `5`, incluso
cuando el conteo sea cero. `averageRating` se redondea a dos decimales.
Estas respuestas no usan ETag; las fichas por ID sí lo usan.

Los casos reproducibles están en `restaurant-review-stats-cases.json`.
