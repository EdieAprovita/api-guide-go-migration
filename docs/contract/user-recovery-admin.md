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
