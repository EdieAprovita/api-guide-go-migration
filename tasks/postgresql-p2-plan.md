# P2 — Base nueva y datos iniciales

## Decisión

La instalación comienza con una base PostgreSQL vacía. No hay una fase de importación ni un dataset de catálogo incluido por defecto.

## Aceptación

- [x] Las migraciones son la única fuente de bootstrap del esquema.
- [x] Los repositorios escriben y leen directamente en PostgreSQL.
- [ ] Añadir un runner de smoke de API contra una base vacía: migrar, iniciar, readiness/deep health y lista pública vacía.
- [ ] Ejecutar create/read con un registro sintético nuevo y comprobar FKs/constraints relevantes.
- [ ] Decidir por separado si el producto necesita contenido inicial y, si procede, diseñar un seed PostgreSQL explícito.

## Verificación

Usar una base aleatoria y descartable con PostgreSQL/PostGIS. El runner debe borrar la base y terminar el proceso de API incluso si falla una aserción. No apuntarlo a una base persistente.
