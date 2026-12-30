# Contrato: reviews públicas de receta

`GET /api/v1/recipes/{id}/reviews` es una lectura pública compatible con
Express. Acepta `page`, `limit`, `rating` y `sort`; la respuesta conserva
`{success:true,data,pagination}` y la paginación `currentPage`, `totalPages`,
`totalItems`, `itemsPerPage`, `hasNext` y `hasPrevious`.

PostgreSQL permanece como fuente de verdad. El repositorio aplica el mismo filtro
legacy de reviews (`entityType` y `entity` o `restaurant`) hasta completar la
normalización de documentos históricos.
