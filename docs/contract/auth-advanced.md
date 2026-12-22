# Contrato: autenticación avanzada

Este slice mantiene JWT HS256 y añade refresh rotativo respaldado por Redis.

| Ruta | Caso | Status | Resultado |
| --- | --- | ---: | --- |
| `POST /api/v1/auth/refresh-token` | Refresh vigente | 200 | `{success:true,message,data:{accessToken,refreshToken}}` |
| `POST /api/v1/auth/refresh-token` | Ausente, expirado o reutilizado | 400/401 | Error sin emitir tokens nuevos |
| `POST /api/v1/auth/logout` | Access token válido | 200 | Blacklist del token, cookie `jwt` eliminada |
| `POST /api/v1/auth/logout` | Token ausente, inválido o revocado | 401 | `{success:false,message}` |
| `POST /api/v1/auth/revoke-all-tokens` | Access token válido | 200 | Revoca refresh y access tokens del usuario |
| `POST /api/v1/auth/revoke-all-tokens` | Token ausente, inválido o revocado | 401 | `{success:false,message}` |

Redis usa las mismas claves que Express: `refresh_token:<userId>`,
`blacklist:<token>` y `user_tokens:<userId>`. El refresh dura 7 días por defecto;
la revocación global dura 24 horas, cubriendo la expiración máxima del access token.

## Configuración

- `JWT_REFRESH_SECRET`: secreto HS256 independiente; su presencia habilita este slice.
- `JWT_REFRESH_TTL`: duración del refresh, por defecto `168h`.
- `REDIS_ADDR`: dirección Redis, por defecto `127.0.0.1:6379`.
- `REDIS_PASSWORD`: contraseña opcional.
- `REDIS_DB`: base numérica opcional, por defecto `0`.

Cuando `JWT_REFRESH_SECRET` está configurado, el proceso hace `PING` a Redis al
arrancar y no inicia si Redis no está disponible.
