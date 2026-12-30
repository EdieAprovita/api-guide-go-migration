# Contrato: reviews públicas de restaurante

`GET /api/v1/restaurants/{restaurantId}/reviews` es una lectura pública.

Acepta `page` (por defecto `1`), `limit` (por defecto `10`, acotado a `1..100`),
`rating` opcional y `sort` (`rating`, `createdAt`, `helpfulCount` o `visitDate`,
con `-` para ordenar de forma descendente). La respuesta conserva el envelope
`{success:true,data,pagination}` de Express y la paginación compatible.

El filtro consulta tanto `entity` como el campo legacy `restaurant`, siempre que
`entityType` sea `Restaurant`. PostgreSQL continúa siendo la fuente de verdad.
