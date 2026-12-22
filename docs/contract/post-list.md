# `GET /api/v1/posts/`

Implementado como lectura pública. Devuelve `{ success, message, data }` con
`Posts fetched successfully`, conserva arrays `likes` y `comments` como arrays
vacíos en documentos legacy nulos y ordena por `createdAt` descendente. Los
fallos del servicio mantienen el `404` legado de Express.
