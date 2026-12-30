# P3 — Repositorios PostgreSQL por dominio

## Estado

- [x] Usuarios, posts, likes/comentarios, negocios, restaurantes, doctores, mercados, recetas, santuarios y profesiones.
- [x] Reviews, helpful votes, agregados transaccionales y aliases públicos de entidad.
- [x] Guardados, perfiles profesionales y moderación con FKs y transacciones.
- [x] Búsqueda espacial con PostGIS y campos de dominio JSONB.
- [ ] Pasar la suite completa y todos los runners después de retirar los adaptadores de persistencia anteriores.
- [ ] Revisión independiente final de interfaces, IDs y consultas SQL.

## Invariantes

- Los IDs expuestos por `/api/v1` siguen siendo strings hexadecimales de 24 caracteres.
- Una base recién migrada es válida aunque no tenga filas de catálogo.
- Unicidad, relaciones y orden de historiales se verifican con constraints y consultas PostgreSQL.
- No hay doble escritura ni selección por flags de store.
