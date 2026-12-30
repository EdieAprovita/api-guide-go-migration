# Listados públicos de catálogos

Implementados en Go:

- `GET /api/v1/businesses/` → `Businesses fetched successfully`.
- `GET /api/v1/recipes/` → `{ success, data }` sin `message`, como Express.
- `GET /api/v1/professions/` → `Professions fetched successfully`.
- `GET /api/v1/sanctuaries/` → `Sanctuaries fetched successfully`.
- `GET /api/v1/professionalProfile/` → `Professions fetched successfully`,
  conservando el mensaje incorrecto existente en Node.

Todos aceptan también la ruta sin slash final, leen PostgreSQL mediante el cliente
compartido y devuelven `404` ante fallos del servicio para preservar el mapeo
legado de los controladores Express. No se agregaron filtros ni paginación.
