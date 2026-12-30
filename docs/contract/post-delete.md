# Contrato: eliminación de post

`DELETE /api/v1/posts/{id}` requiere un access token JWT en `Authorization: Bearer ...` o en la cookie `jwt`.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Eliminación del propietario | 200 | `{success:true,message:"Post deleted successfully"}` |
| Token ausente/inválido | 401 | No se elimina el post |
| Usuario inactivo/eliminado | 401 | No se elimina el post |
| Usuario no propietario | 403 | No se elimina el post |
| Usuario inexistente | 404 | No se elimina el post |
| ID inválido | 400 | No se elimina el post |
| Post inexistente | 404 | No se elimina el post |
| Error de PostgreSQL | 500 | No se expone el detalle interno |

El borrado elimina el post por `_id` y `username`. Una lectura posterior devuelve `404`;
