# PostgreSQL deployment baseline

La API Go requiere PostgreSQL con PostGIS y una base vacía por entorno. Aplicar las migraciones versionadas con `cmd/migrate-postgres` antes del arranque. La API no importa datos de otro servicio ni migra esquemas al iniciar.

## Probes y operación

- `/health` confirma que el proceso responde.
- `/health/ready` y `/health/deep` verifican PostgreSQL.
- Redis es opcional y se informa en deep health solo cuando está configurado.
- Mantener `POSTGRES_URL`, secretos JWT y credenciales fuera del repositorio.
- Antes de recibir tráfico, ejecutar el smoke fresh de PostgreSQL y comprobar registro y lecturas sintéticas.

Los despliegues deben conservar backups PostgreSQL y probar restauración en el mismo entorno. La API y su base se administran de forma independiente del servicio TypeScript.
