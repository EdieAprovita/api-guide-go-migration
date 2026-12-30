# Contrato: eliminación administrativa de restaurante

`DELETE /api/v1/restaurants/{id}` requiere access token Bearer/cookie `jwt` con `role: "admin"`.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Eliminación válida | 200 | `{success:true,message:"Restaurant deleted successfully"}` |
| Token ausente/inválido | 401 | No se elimina el restaurante |
| Usuario inexistente | 404 | No se elimina el restaurante |
| Usuario inactivo/eliminado | 401 | No se elimina el restaurante |
| Role distinto de admin | 403 | No se elimina el restaurante |
| ID inválido | 400 | No se elimina el restaurante |
| Restaurante inexistente | 404 | No se elimina el restaurante |
| Hay reseñas o elementos guardados relacionados | 409 | No se borra el restaurante ni sus datos relacionados |
| Error de PostgreSQL | 500 | No se expone el detalle interno |

El borrado se ejecuta contra el `_id` validado. Una lectura posterior devuelve `404`;
