# Contrato: ficha pública de santuario

`GET /api/v1/sanctuaries/{id}` es público y conserva el envelope de Express.

| Caso | Status | Cuerpo/headers |
| --- | ---: | --- |
| ObjectId válido y documento presente | 200 | `{success:true,message,data}` |
| `If-None-Match` coincide | 200 | se devuelve el cuerpo; Express no aplica 304 |
| ObjectId ausente o inválido | 404 | `{success:false,message}` |
| Documento inexistente | 404 | `{success:false,message}` |
| Dependencia Mongo no disponible | 500 | `{success:false,message}` |

`data` conserva `_id`, `sanctuaryName`, `author`, `address`, `location`,
`image`, `typeofSanctuary`, `animals`, `capacity`, `caretakers`, `contact`,
`reviews`, `rating`, `numReviews`, `createdAt` y `updatedAt` cuando existan.
