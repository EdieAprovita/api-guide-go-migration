# Contrato: ficha pública de receta

`GET /api/v1/recipes/{id}` es público y conserva el envelope de Express.

| Caso | Status | Cuerpo/headers |
| --- | ---: | --- |
| ObjectId válido y documento presente | 200 | `{success:true,message,data}` y `ETag` |
| `If-None-Match` coincide | 304 | sin cuerpo, mismo `ETag` |
| ObjectId ausente o inválido | 404 | `{success:false,message}` |
| Documento inexistente | 404 | `{success:false,message}` |
| PostgreSQL no disponible | 500 | `{success:false,message}` |

`data` conserva los campos persistidos por el forma pública de la API: `_id`, `title`,
`author`, `description`, `instructions`, `ingredients`, `cookingTime`,
`rating`, `numReviews`, `reviews`, `createdAt` y `updatedAt`, además de campos
opcionales legacy cuando existan.
