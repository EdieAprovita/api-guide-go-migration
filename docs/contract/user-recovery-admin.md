# Recuperación y administración de usuarios

## Recuperación

- `POST /api/v1/users/forgot-password` valida el email y siempre responde un
  mensaje genérico para no revelar si la cuenta existe.
- `PUT /api/v1/users/reset-password` consume un token de un solo uso con
  expiración de 30 minutos y exige una contraseña fuerte.
- El token se almacena únicamente como hash; nunca se devuelve en la respuesta.

## Administración

`GET /api/v1/users` y `GET/DELETE /api/v1/users/:id` requieren un usuario
administrador. Las respuestas no incluyen contraseñas ni hashes de recuperación.

## SMTP local

`RESET_SMTP_ADDR` enables delivery only to a loopback SMTP server (`localhost`, `127.0.0.1`, or `::1`) using `host:port`; non-loopback configuration fails at startup. `RESET_SMTP_FROM` defaults to `no-reply@localhost`. The local server must not require credentials. With SMTP unset, forgot-password returns 503 before storing a token. Delivery runs asynchronously so SMTP latency does not disclose account existence. A failed delivery keeps the generic 200 response and does not log the token or address; the user can retry. The in-memory send may be lost if the local process exits before delivery.

The email contains the one-time token, which the client submits as `token` with `password` to `PUT /api/v1/users/reset-password`. Tokens expire after 30 minutes and are consumed once. There is no hosted email or cloud delivery configuration in this local-only project.

La sincronización entre login/registro y reset usa un lock dentro del proceso, adecuado para esta ejecución local de una sola API. Si se ejecutan varias réplicas, hace falta una versión de credenciales persistida y verificada por los validadores de sesión; el lock no coordina procesos distintos. Si Redis no está configurado, JWT access ya emitidos siguen vigentes hasta su TTL.
