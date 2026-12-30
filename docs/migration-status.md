# Estado de la API PostgreSQL-native

Actualizado: 2026-12-29

## Arquitectura actual

- PostgreSQL/PostGIS es la única base de `cmd/api`; `POSTGRES_URL` es obligatorio.
- La configuración no contiene selección de store por dominio.
- Los IDs internos conservan el contrato JSON de 24 caracteres hexadecimales sin dependencia de una base.
- Redis es opcional para refresh tokens y cache.
- Una base vacía obtiene el esquema mediante `cmd/migrate-postgres`; no se cargan datos ni catálogos automáticamente.
- La API conserva sus rutas `/api/v1` y sirve OpenAPI embebido.

## Cambios hechos en este turno

- Se reemplazó el modo híbrido por construcción directa de todos los repositorios PostgreSQL.
- Se retiraron cliente/adaptadores de persistencia previos, auditorías e importadores.
- Se retiró el driver de base de `go.mod` y de `go.sum`.
- CI dejó de iniciar la base anterior y de ejecutar el runner de importación; conserva los checks PostgreSQL.
- Se actualizó arquitectura, bootstrap, health y task plan. Ver [ADR-001](decisions/0001-postgresql-native-fresh-install.md).

## Comprobaciones

La suite completa debe repetirse después de la retirada de adaptadores. Los runners PostgreSQL deben ejecutarse sobre un servicio local descartable. El smoke debe iniciar la API contra una base vacía ya migrada y verificar health, readiness, deep health y lecturas públicas vacías.

## Pendiente

- Smoke de API sobre base fresca y suite Go/Node/OpenAPI/race posterior a los cambios.
- Revisión independiente final de contratos, IDs, constraints, consultas y documentación.
- Configuración y verificación de staging/producción: backup/restore, TLS, roles, conexiones, observabilidad y rollback. Este repositorio no ejecuta despliegues externos.
