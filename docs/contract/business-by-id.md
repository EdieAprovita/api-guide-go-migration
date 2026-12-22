# Contrato: ficha pública de negocio

`GET /api/v1/businesses/{id}` es público y sigue el mismo envelope que Express:

| Caso | Status | Cuerpo/headers |
| --- | ---: | --- |
| ObjectId válido y documento presente | 200 | `{success:true,message,data}` y `ETag` |
| `If-None-Match` coincide | 304 | sin cuerpo, mismo `ETag` |
| ObjectId ausente o inválido | 400 | `{success:false,message}` |
| Documento inexistente | 404 | `{success:false,message}` |
| Dependencia Mongo no disponible | 500 | `{success:false,message}` |

La forma de `data` conserva `_id`, `namePlace`, `author`, `address`, `location`,
`image`, `contact`, `budget`, `typeBusiness`, `hours`, `reviews`, `rating`,
`numReviews`, `createdAt` y `updatedAt` cuando existan.
