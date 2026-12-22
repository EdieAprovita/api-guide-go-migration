# Reviews de catálogo

## Rutas

`POST /api/v1/{doctors|markets|recipes|professions|sanctuaries}/:id/reviews`

Los aliases legacy `POST /api/v1/{colección}/add-review/:id` siguen activos.

## Seguridad y validación

- Requiere Bearer JWT o cookie `jwt`.
- `author` se deriva de `sub`; no se acepta autoría del body.
- El usuario debe existir, estar activo y no estar eliminado.
- La entidad debe existir.
- `rating` es 1–5; `title` 5–100 caracteres; `content` 10–1000.
- Se rechazan campos desconocidos, JSON múltiple y opcionales `null`.

## Persistencia y respuesta

Se persisten `author`, `entityType`, `entity`, `rating`, `title`, `content`, `visitDate`, `recommendedDishes` y `tags`. La respuesta exitosa es HTTP 200 con `{ success, message, data }`; un review duplicado devuelve 409. Profesiones conserva `entityType: Business` por compatibilidad con Express.
