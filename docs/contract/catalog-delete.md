# Conflictos al borrar elementos de catálogo

Las rutas `DELETE /api/v1/businesses/{id}`, `doctors/{id}`, `markets/{id}`, `professions/{id}`, `recipes/{id}`, `restaurants/{id}` y `sanctuaries/{id}` conservan los registros relacionados.

Si el elemento tiene reseñas, la API responde `409 Conflict`. Para restaurantes y recetas también responde `409` cuando quedan elementos guardados por usuarios. La operación es transaccional: ante ese conflicto no elimina el catálogo ni sus relaciones. El cliente debe retirar o resolver explícitamente esas relaciones antes de volver a intentar el borrado.
