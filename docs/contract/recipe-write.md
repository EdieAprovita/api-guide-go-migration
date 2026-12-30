# Escrituras de recetas

## Rutas

- `POST /api/v1/recipes`
- `PUT /api/v1/recipes/:id`
- `DELETE /api/v1/recipes/:id`

Crear requiere JWT/cookie y usuario activo. Actualizar y borrar requieren además
un usuario administrador. La autoría se deriva de `sub` del JWT; no se acepta
`author` enviado por el cliente.

## Contrato

La creación devuelve `201` con `{ "success": true, "data": recipe }`. El update
devuelve `200` con el mismo envelope. Delete devuelve `204` sin body, como hace
Express en esta ruta. Se rechazan campos desconocidos, JSON múltiple y recetas
sin título, descripción, instrucciones, ingredientes o tiempo de cocción.

La implementación mantiene `title` como clave única y convierte duplicados de
PostgreSQL en error de validación `400` para conservar el comportamiento del
controlador Express.
