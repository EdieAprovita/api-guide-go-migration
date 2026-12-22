# Contrato: actualización de post

`PUT /api/v1/posts/{id}` requiere un access token JWT en `Authorization: Bearer ...` o en la cookie `jwt`.

Payload parcial permitido:

```json
{
  "text": "Texto actualizado",
  "name": "Nombre opcional",
  "avatar": "Avatar opcional"
}
```

Debe enviarse al menos un campo. `text` se recorta y admite 1–5000 caracteres Unicode; `name` y `avatar` admiten hasta 200 caracteres. Los campos omitidos se conservan. Campos desconocidos, valores `null`, JSON inválido y texto vacío se rechazan.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Actualización del propietario | 200 | `success:true`, `message:"Post updated successfully"` y `data` actualizado |
| Token ausente/inválido | 401 | No se modifica el post |
| Usuario inactivo/eliminado | 401 | No se modifica el post |
| Usuario no propietario | 403 | No se modifica el post |
| Usuario inexistente | 404 | No se modifica el post |
| ID o payload inválido | 400 | No se modifica el post |
| Post inexistente | 404 | No se modifica el post |
| Error de Mongo | 500 | No se expone el detalle interno |

La operación usa un filtro Mongo atómico por `_id` y `username`, preserva `likes`/`comments` y actualiza `updatedAt`. Node continúa siendo el escritor principal hasta completar staging, backup, canary y rollback.
