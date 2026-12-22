# Contrato: like de post

`POST /api/v1/posts/like/{id}` requiere un access token JWT en `Authorization: Bearer ...` o en la cookie `jwt`.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Like válido | 200 | `success:true`, `message:"Post liked successfully"` y `data` con el array de likes |
| Token ausente/inválido | 401 | No se modifica el post |
| Usuario inexistente, inactivo o eliminado | 401 | No se modifica el post |
| ID inválido | 400 | No se modifica el post |
| Post inexistente | 404 | No se modifica el post |
| Usuario ya dio like | 409 | No se duplica el like |
| Error de Mongo | 500 | No se expone el detalle interno |

El usuario se deriva exclusivamente del `sub` del JWT. Mongo usa una actualización atómica con `$addToSet`; el resultado conserva un único like por usuario y actualiza `updatedAt`. Node continúa siendo el escritor principal hasta completar staging, backup, canary y rollback.
