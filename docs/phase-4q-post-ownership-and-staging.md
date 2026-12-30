# Fase 4Q — ownership legacy y preparación de staging

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Ownership legacy

- Añadido `cmd/audit-post-ownership` en modo exclusivamente dry-run.
- El reporte cuenta `scanned`, `owned`, `missingOwner` y devuelve una muestra de IDs sin propietario.
- No se infiere el autor desde texto, comentarios u otros campos: un backfill requiere un mapping explícito aprobado, backup y operación reversible.
- Verificado contra MongoDB temporal con un documento owned y uno legacy: `scanned=2`, `owned=1`, `missingOwner=1`.

Ejecución:

```sh
go run ./cmd/audit-post-ownership \
  -uri "$MONGODB_URI" \
  -database "$MONGODB_DATABASE" \
  -sample 50
```

## Staging

La matriz Node/Go queda preparada, pero no se marca como ejecutada sin `NODE_BASE_URL`, `GO_BASE_URL`, región/revisión desplegada, secretos ya existentes y métricas de errores, latencia, CPU, memoria y conexiones. Hasta entonces Node sigue siendo el único escritor y no se habilita canary.

## Siguiente gate

Obtener los accesos de staging, ejecutar contratos de lectura y writes autenticados con datos sintéticos, comparar p50/p95/p99 y validar rollback/read-after-write antes de cambiar tráfico.
