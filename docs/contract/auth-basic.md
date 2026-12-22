# Contrato: autenticación básica (piloto Go)

Este slice migra registro, login y perfil protegido sin refresh tokens, Redis,
revocación ni reset por correo.

| Ruta | Caso | Status | Resultado |
| --- | --- | ---: | --- |
| `POST /api/v1/users/register` | Datos válidos | 201 | Usuario sanitizado y `token`; cookie HttpOnly `jwt` |
| `POST /api/v1/users/register` | Datos inválidos o email duplicado | 400 | `{success:false,message}` |
| `POST /api/v1/users/login` | Credenciales válidas | 200 | Usuario sanitizado y `token`; cookie HttpOnly `jwt` |
| `POST /api/v1/users/login` | Credenciales inválidas | 401 | `{success:false,message}` |
| `GET /api/v1/users/profile` | Bearer/cookie válido | 200 | Usuario sanitizado sin password |
| `GET /api/v1/users/profile` | Token ausente, inválido o expirado | 401 | `{success:false,message}` |
| `GET /api/v1/users/profile` | Usuario inexistente | 404 | `{success:false,message}` |

Registro exige username de 2–50 caracteres, email válido y password de 8–128
caracteres con minúscula, mayúscula, número y uno de `@$!%*?&`.

La configuración usa `JWT_SECRET`, `JWT_ISSUER` (por defecto
`vegan-guide-api`), `JWT_AUDIENCE` (por defecto `vegan-guide-client`) y
`JWT_ACCESS_TTL` (por defecto `15m`). Refresh tokens, Redis, revocación,
logout y reset de contraseña quedan fuera de este slice.
