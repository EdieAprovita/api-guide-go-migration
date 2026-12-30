# Contrato: actualización de review

`PUT /api/v1/reviews/{id}` requiere access token Bearer o cookie `jwt` y sólo el autor de la review puede modificarla.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Patch válido | 200 | `{success:true,data}` con `updatedAt` renovado |
| Body `{}` | 200 | Actualiza únicamente `updatedAt`, igual que Express |
| Token ausente/inválido | 401 | No se modifica la review |
| Usuario inexistente | 404 | No se modifica la review |
| Usuario inactivo/eliminado | 401 | No se modifica la review |
| ID inválido | 400 | No se modifica la review |
| Review inexistente | 404 | No se modifica la review |
| Usuario no propietario | 403 | No se modifica la review |
| Campos desconocidos, `null` o inválidos | 400 | No se modifica la review |
| Error de PostgreSQL | 500 | No se expone el detalle interno |

Los campos opcionales son `rating` entero `1..5`, `title` de `5..100`, `content` de `10..1000`, `visitDate` no futura, `recommendedDishes` con elementos de hasta 50 y `tags` con elementos de hasta 30. Los textos se recortan antes de persistir.

La actualización usa un filtro PostgreSQL atómico por `_id` y `author`, y mantiene intactos los campos omitidos. La invalidación Redis ocurre después del write y no revierte una actualización válida si Redis falla.
