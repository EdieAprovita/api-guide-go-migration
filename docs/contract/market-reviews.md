# Contrato: reviews públicas de mercado

`GET /api/v1/markets/{id}/reviews` es público.

Parámetros compatibles: `page` (mínimo 1), `limit` (1–100), `rating` (1–5)
y `sort` (`rating`, `createdAt`, `helpfulCount` o `visitDate`, con `-` para
descenso). Los valores inválidos vuelven al comportamiento seguro por defecto.

La respuesta conserva `{success:true,data,pagination}` y los campos
`currentPage`, `totalPages`, `totalItems`, `itemsPerPage`, `hasNext` y
`hasPrevious`. El filtro mantiene la rama legacy `restaurant` de Express.
