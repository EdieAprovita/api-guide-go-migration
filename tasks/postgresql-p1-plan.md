# P1 — PostgreSQL obligatorio y ciclo de vida

## Aceptación

- [x] `POSTGRES_URL` se valida y es obligatorio para cargar configuración.
- [x] La API crea un pool PostgreSQL compartido y todos los dominios usan repositorios PostgreSQL.
- [x] Readiness y deep health comprueban PostgreSQL.
- [x] El shutdown drena HTTP antes de cerrar PostgreSQL y Redis.
- [x] Se eliminan los flags por dominio y los caminos de persistencia alternativos.

## Verificación

- [x] Tests de configuración y formato hexadecimal de IDs.
- [ ] `go test ./...`, `go vet ./...`, `go build ./...` y `go test -race ./...` después del cambio completo.
- [ ] Smoke de API sobre PostgreSQL nuevo ya migrado.
- [ ] Ejecutar `scripts/postgres-p1-check.sh` en PostgreSQL/PostGIS temporal.
