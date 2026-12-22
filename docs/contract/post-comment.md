# Contrato: comentario de post

`POST /api/v1/posts/comment/{id}` requiere un access token JWT en `Authorization: Bearer ...` o en la cookie `jwt`.

Payload permitido:

```json
{
  "text": "Comentario",
  "name": "Nombre opcional",
  "avatar": "Avatar opcional"
}
```

`text` es obligatorio, se recorta y admite 1–2000 caracteres Unicode. `name` y `avatar` admiten hasta 200 caracteres. Los campos desconocidos, valores `null`, JSON inválido y texto vacío se rechazan.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Comentario válido | 201 | `success:true`, `message:"Comment added successfully"` y `data` con los comentarios |
| Token ausente/inválido | 401 | No se modifica el post |
| Usuario inexistente, inactivo o eliminado | 401 | No se modifica el post |
| Payload o ID inválido | 400 | No se modifica el post |
| Post inexistente | 404 | No se modifica el post |
| Error de Mongo | 500 | No se expone el detalle interno |

El usuario y la fecha se derivan del JWT y del servidor. Mongo agrega el comentario con `$push`, inicializa `comments` si el campo era nulo/ausente y actualiza `updatedAt`. Node continúa siendo el escritor principal hasta completar staging, backup, canary y rollback.
