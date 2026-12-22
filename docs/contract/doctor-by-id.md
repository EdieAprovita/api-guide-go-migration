# Contrato: ficha pública de doctor

`GET /api/v1/doctors/{id}` es público y conserva el envelope de Express:

| Caso | Status | Cuerpo/headers |
| --- | ---: | --- |
| ObjectId válido y documento presente | 200 | `{success:true,message,data}` y `ETag` |
| `If-None-Match` coincide | 304 | sin cuerpo, mismo `ETag` |
| ObjectId ausente o inválido | 400 | `{success:false,message}` |
| Documento inexistente | 404 | `{success:false,message}` |
| Dependencia Mongo no disponible | 500 | `{success:false,message}` |

`data` conserva `_id`, `doctorName`, `author`, `address`, `location`, `image`,
`specialty`, `contact`, `reviews`, `rating`, `numReviews`, `createdAt` y
`updatedAt` cuando existan.
