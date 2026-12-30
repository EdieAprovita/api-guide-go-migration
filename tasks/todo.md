# Estado de tareas — PostgreSQL-native

## Implementado

- [x] PostgreSQL/PostGIS como único backend de `cmd/api`; `POSTGRES_URL` es obligatorio.
- [x] Repositorios de todos los dominios sobre un pool compartido.
- [x] IDs propios aleatorios con representación JSON hex de 24 caracteres.
- [x] Migraciones versionadas y comandos locales P0/P1/P3 con bases descartables.
- [x] Redis opcional para refresh/cache; health/readiness de PostgreSQL.
- [x] Retirar driver, repositorios, cliente, auditor e importador de la base anterior.
- [x] CI usa solo PostgreSQL/PostGIS y no necesita servicio de base adicional.
- [x] Documentar bootstrap vacío y registrar la decisión en ADR-001.

## Verificación pendiente tras retirada completa

- [ ] `sh scripts/verify-local.sh`.
- [ ] `go test -race ./...`.
- [ ] `go vet ./...` y `go build ./...`.
- [ ] Runners P0/P1/P3 con PostgreSQL/PostGIS descartable.
- [ ] Smoke de API con base vacía recién migrada, sin variables ni servicio de otra base.
- [ ] Revisar OpenAPI, health/deep health, fixtures y todos los documentos activos.
- [ ] Auditoría independiente del diff y de las consultas/constraints SQL.

## Despliegue externo

- [ ] Configurar PostgreSQL/rol/backup/probes/observabilidad en el entorno destino.
- [ ] Ejecutar staging y aprobar backup/restore, límites, TLS y rollback antes de producción.

La base fresca queda vacía; no se ha aprobado ni añadido un seed de catálogo.
