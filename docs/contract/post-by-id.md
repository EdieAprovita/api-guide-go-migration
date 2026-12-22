# Contrato: ficha pública de post

`GET /api/v1/posts/{id}` es público y conserva el envelope de Express.

| Caso | Status | Cuerpo/headers |
| --- | ---: | --- |
| ObjectId válido y documento presente | 200 | `{success:true,message,data}` |
| `If-None-Match` coincide | 200 | se devuelve el cuerpo; Express no aplica 304 |
| ObjectId ausente o inválido | 404 | `{success:false,message}` |
| Documento inexistente | 404 | `{success:false,message}` |
| Dependencia Mongo no disponible | 500 | `{success:false,message}` |

`data` conserva `_id`, `username`, `text`, `name`, `avatar`, `likes`,
`comments`, `createdAt` y `updatedAt` cuando existan.
