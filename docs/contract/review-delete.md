# Contrato: eliminación de review

`DELETE /api/v1/reviews/{id}` requiere access token Bearer o cookie `jwt` y sólo el autor de la review puede eliminarla.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Eliminación válida | 200 | `{success:true,message:"Review deleted successfully"}` |
| Token ausente/inválido | 401 | No se elimina la review |
| Usuario inexistente | 404 | No se elimina la review |
| Usuario inactivo/eliminado | 401 | No se elimina la review |
| ID inválido | 400 | No se elimina la review |
| Review inexistente | 404 | No se elimina la review |
| Usuario no propietario | 403 | No se elimina la review |
| Error de PostgreSQL | 500 | No se expone el detalle interno |

La eliminación usa un filtro PostgreSQL atómico por `_id` y `author`. Después del borrado se invalida la caché de reviews; un fallo de Redis no cambia el `200` ni revierte el borrado. Una lectura posterior de la review devuelve `404`.
