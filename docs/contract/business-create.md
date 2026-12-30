# `POST /api/v1/businesses`

Implementado como write protegido por JWT. El autor se deriva del token y no del
payload. Se aceptan los nombres legacy `name`/`category` y los canónicos
`namePlace`/`typeBusiness`; PostgreSQL persiste siempre la forma canónica.

La respuesta es `201` con `Business created successfully`; payload inválido es
`400`, falta de autenticación `401` y nombre duplicado `409`.

La validación exige `name`/`namePlace`, `address`, `category`/`typeBusiness`,
`image` y `hours`, alineado con los campos requeridos por el modelo de la API TypeScript.

También están implementados `PUT /api/v1/businesses/:id` y
`DELETE /api/v1/businesses/:id`, ambos restringidos a usuarios admin. Delete devuelve `409` si hay reseñas relacionadas; update es
parcial y delete devuelve `Business deleted successfully`.
