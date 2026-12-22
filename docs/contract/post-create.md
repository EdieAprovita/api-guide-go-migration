# Contrato: creación de posts

`POST /api/v1/posts` requiere un access token JWT en `Authorization: Bearer ...` o en la cookie `jwt`.

## Payload

```json
{
  "text": "Contenido del post",
  "name": "Nombre visible opcional",
  "avatar": "URL o identificador de avatar opcional",
  "username": "valor legado ignorado"
}
```

`text` es obligatorio, se recorta y admite 1–5000 caracteres Unicode. `name` y `avatar` son opcionales y admiten hasta 200 caracteres. `username` se acepta únicamente para clientes antiguos; nunca se usa para autorizar ni para persistir la autoría. Los campos desconocidos, valores `null` y JSON inválido se rechazan.

## Respuestas

| Caso | Status | Resultado |
| --- | ---: | --- |
| Creación válida | 201 | `success:true`, `message:"Post created successfully"` y `data` |
| Token ausente/inválido | 401 | No se crea el post |
| Usuario inexistente | 404 | No se crea el post |
| Usuario inactivo/eliminado | 401 | No se crea el post |
| Payload inválido | 400 | No se crea el post |
| Repositorio no configurado | 501 | No se crea el post |
| Error de Mongo | 500 | No se expone el detalle interno |

El `username` persistido se deriva exclusivamente del `sub` del JWT como `ObjectId`. `likes` y `comments` siempre se inicializan como arrays vacíos para conservar el documento esperado por Node/Mongoose. Node continúa siendo el escritor principal hasta completar staging, backup, canary y rollback.
