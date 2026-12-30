# PostgreSQL deployment runbook

La API Go es un servicio independiente con PostgreSQL/PostGIS como única base. No comparte escrituras ni requiere sincronización con la API TypeScript. Cada entorno debe comenzar con su propia base PostgreSQL vacía; no se importan bases ni fixtures de producción.

## Preflight

1. Confirmar revisión, región, recursos, URL PostgreSQL y política de secretos con el propietario del entorno.
2. Crear una base PostgreSQL vacía con PostGIS disponible.
3. Ejecutar `go run ./cmd/migrate-postgres` con `POSTGRES_URL` apuntando solo a esa base.
4. Configurar `JWT_SECRET` y demás variables del entorno sin guardarlas en el repositorio.
5. Iniciar la API y comprobar `/health`, `/health/ready`, `/health/deep` y `/api-docs/openapi.yaml`.

## Corte y rollback

Desplegar la API Go como servicio separado y validar registro, login, lecturas y escrituras sintéticas antes de dirigirle tráfico. Si falla un gate, retirar tráfico de la API Go y corregir o restaurar su base desde el backup PostgreSQL del entorno. La API TypeScript y sus datos no participan en este procedimiento.

## Gate local reproducible

```sh
PGHOST=127.0.0.1 PGPORT=55439 PGUSER=postgres sh scripts/postgres-fresh-check.sh
```

Este comando crea y elimina una base temporal vacía, aplica migraciones y verifica health, readiness, deep health y registro de usuario. No ejecuta importación ni carga contenido de catálogo.
