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
| Error de Mongo | 500 | No se expone el detalle interno |

El borrado se ejecuta contra el `_id` validado. Una lectura posterior devuelve `404`; Node continúa como escritor principal hasta completar staging, backup y rollback.
