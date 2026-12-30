# Restaurantes guardados

Rutas locales protegidas por JWT:

- `POST /api/v1/saved/restaurants` con `{ "restaurantId": "<ObjectID>" }`. Responde `created: true` al insertar y `false` cuando ya estaba guardado.
- `GET /api/v1/saved/restaurants` devuelve solo los guardados del usuario autenticado.
- `DELETE /api/v1/saved/restaurants/{restaurantId}` quita el guardado del usuario autenticado y es idempotente.

El `userId` siempre se deriva de la identidad validada. PostgreSQL aplica un índice único compuesto por usuario y restaurante.

## Recetas guardadas

- `POST /api/v1/saved/recipes` con `{ "recipeId": "<ObjectID>" }` valida que la receta exista y devuelve `201` en la primera alta o `200` si ya estaba guardada.
- `GET /api/v1/saved/recipes` devuelve solo las recetas del usuario autenticado.
- `DELETE /api/v1/saved/recipes/{recipeId}` elimina el guardado del usuario y es idempotente.

PostgreSQL usa la colección `savedRecipes` y un índice único compuesto por usuario y receta.
