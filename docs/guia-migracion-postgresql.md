# Guía de instalación PostgreSQL nueva

La API se instala sobre una base PostgreSQL/PostGIS nueva. No se importan documentos anteriores ni se hace coexistencia de escritores. La arquitectura y la decisión están en [ADR-001](decisions/0001-postgresql-native-fresh-install.md).

## Bootstrap

1. Crear una base vacía y un usuario de aplicación con permisos sobre su esquema.
2. Configurar `POSTGRES_URL` para esa base.
3. Aplicar las migraciones versionadas:

   ```sh
   POSTGRES_URL='postgres://app@127.0.0.1:5432/api_guide?sslmode=disable' go run ./cmd/migrate-postgres
   ```

4. Iniciar la API:

   ```sh
   POSTGRES_URL='postgres://app@127.0.0.1:5432/api_guide?sslmode=disable' go run ./cmd/api
   ```

La base queda vacía después del bootstrap. No hay un seed de catálogo predeterminado. Las cuentas nuevas se crean mediante el flujo público de registro y el contenido se agrega por las rutas autorizadas de la API.

## Operación

- `/health` verifica que el proceso responde.
- `/health/ready` y `/health/deep` comprueban PostgreSQL.
- `/health/deep` incluye Redis solo si la API lo inicializó.
- `cmd/migrate-postgres` aplica migraciones idempotentes bajo lock de PostgreSQL. Ejecútalo como paso controlado antes del proceso de API.
- Los runners P0, P1 y P3 crean bases locales aleatorias y las eliminan al terminar. Úsalos únicamente contra PostgreSQL/PostGIS descartable.

## Verificación local

```sh
sh scripts/verify-local.sh
go test -race ./...
PGHOST=127.0.0.1 PGPORT=55439 PGUSER=postgres sh scripts/postgres-p0-check.sh
PGHOST=127.0.0.1 PGPORT=55439 PGUSER=postgres sh scripts/postgres-p1-check.sh
PGHOST=127.0.0.1 PGPORT=55439 PGUSER=postgres sh scripts/postgres-p3-check.sh
```

El plan de despliegue externo debe comprobar backup/restore, permisos del rol, probes, observabilidad, TLS, límites de conexión y rollback de versión. No se realiza canary ni despliegue desde estos scripts locales.
