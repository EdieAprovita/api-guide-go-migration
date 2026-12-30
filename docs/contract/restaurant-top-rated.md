# `GET /api/v1/restaurants/top-rated`

## Estado

Implementado en el piloto Go como lectura pública. El endpoint devuelve reviews,
igual que la implementación efectiva de Express, aunque Swagger lo describa de
forma ambigua como restaurantes.

## Contrato cubierto

- `200` con `{ success: true, message, data }`.
- `404` ante un error del servicio, preservando el mapeo legado de Express.
- `400` para `q`, `sortBy`, `sortOrder`, `page`, `limit` o parámetros desconocidos inválidos.
- PostgreSQL filtra `entityType: "Restaurant"` y `rating >= 4`.
- Orden: `rating DESC`, `helpfulCount DESC`, `createdAt DESC`.
- Límite fijo de 10 reviews, igual que `ReviewService.getTopRatedReviews`.

Los parámetros de búsqueda se validan pero no alteran el resultado porque el
controlador Express actual tampoco los aplica después de validarlos.

## Diferencia pendiente

Express hace `populate('author', 'name')`; Go conserva por ahora el ObjectId de
`author`, consistente con el repositorio de reviews existente. Debe decidirse
en la comparación de staging si se añade una proyección de usuario o se conserva
la forma efectiva actual del piloto.

## Verificación

- Fixture HTTP local: 200, query válida, 400 y fallo de dependencia.
- PostgreSQL local real: se sembraron ratings 5/4/3 y otra entidad; la respuesta
  devolvió sólo los dos ratings de restaurante `>= 4`, en orden correcto.
- La base temporal se eliminó al finalizar la prueba.
