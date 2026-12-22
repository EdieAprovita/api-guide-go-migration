# Contrato: unlike de post

`POST /api/v1/posts/unlike/{id}` requiere un access token JWT en `Authorization: Bearer ...` o en la cookie `jwt`.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Unlike válido | 200 | `success:true`, `message:"Post unliked successfully"` y `data` con los likes restantes |
| Token ausente/inválido | 401 | No se modifica el post |
| Usuario inexistente, inactivo o eliminado | 401 | No se modifica el post |
| ID inválido | 400 | No se modifica el post |
| Post inexistente | 404 | No se modifica el post |
| Usuario no había dado like | 404 | No se modifica el post |
| Error de Mongo | 500 | No se expone el detalle interno |

La eliminación usa un filtro atómico por `_id` y `likes.username`, actualiza `updatedAt` y devuelve el array de likes restante. Node continúa siendo el escritor principal hasta completar staging, backup, canary y rollback.
