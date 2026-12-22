# Runbook de paridad y canary en staging

Este runbook evita enviar tráfico a Go hasta que Node y Go hayan sido
comparados con la misma configuración y datos sintéticos.

## Preflight

1. Confirmar servicio, región, revisión, puerto, CPU, memoria, concurrencia,
   secretos, probes y porcentaje de tráfico con el propietario del entorno.
2. Verificar que ambos servicios responden `/health` y que `/health/ready`
   refleja correctamente MongoDB disponible/no disponible.
3. Definir URLs sin credenciales incrustadas y exportarlas solo en el entorno
   de ejecución:

```sh
export NODE_BASE_URL='https://node-staging.example'
export GO_BASE_URL='https://go-staging.example'
```

## Contrato

Ejecutar toda la matriz versionada en ambos servicios. El runner descubre todos
los `*-cases.json`, compara status Node/Go y emite un JSON que debe conservarse
como artefacto de la revisión:

```sh
node scripts/staging-gate.mjs "$NODE_BASE_URL" "$GO_BASE_URL" \
  > staging-contract-matrix.json
```

El comando termina con código distinto de cero si algún caso difiere. Para
ejecutar un fixture aislado:

```sh
node scripts/contract-compare.mjs \
  "$NODE_BASE_URL" "$GO_BASE_URL" \
  docs/contract/restaurant-by-id-cases.json
```

Repetir con los fixtures de reviews y estadísticas que correspondan al tráfico
que se vaya a enrutar.

## Rendimiento

Ejecutar primero una prueba caliente y después una fría, guardando el JSON como
artefacto de la revisión:

```sh
node scripts/http-benchmark.mjs "$GO_BASE_URL" \
  /api/v1/restaurants/<id> 1000 25 > go-restaurant-hot.json
node scripts/http-benchmark.mjs "$NODE_BASE_URL" \
  /api/v1/restaurants/<id> 1000 25 > node-restaurant-hot.json
```

Comparar p50/p95/p99, 2xx/4xx/5xx, CPU, memoria, conexiones y cold start.
No avanzar si aparecen 5xx nuevos o si p95/p99 superan el umbral acordado
(inicialmente +10%/+15% respecto a Node y al SLO, usando el más estricto).

## Canary y rollback

1. Enviar primero 1% del tráfico de la superficie de lectura acordada.
2. Observar errores, latencia, saturación y lecturas posteriores a escrituras
   hechas por Node durante al menos un periodo operativo completo.
3. Subir gradualmente solo si los gates permanecen verdes.
4. Ante cualquier gate rojo, devolver el porcentaje anterior, conservar los
   artefactos y volver a Node; MongoDB mantiene un único escritor.

La ejecución real queda pendiente de URLs, permisos y observabilidad del
staging del propietario.

## Estado del gate actual

La Fase 2 está preparada pero no ejecutada contra infraestructura real. Para
continuar hacen falta, como mínimo, `NODE_BASE_URL`, `GO_BASE_URL`, región y
revisión desplegada, acceso a los secretos ya existentes y métricas de errores,
latencia, CPU, memoria y conexiones. Sin esos datos no se deben marcar como
verdes la comparación Node/Go, el canary, el read-after-write ni el rollback.

## Ownership legacy de posts

Antes de cualquier canary de writes, ejecutar el auditor dry-run y conservar el JSON como artefacto:

```sh
go run ./cmd/audit-post-ownership \
  -uri "$MONGODB_URI" \
  -database "$MONGODB_DATABASE" \
  -sample 50 > post-ownership-audit.json
```

Si `missingOwner` es mayor que cero, no inferir propietarios ni habilitar `PUT/DELETE` de posts en Go. Preparar un mapping explícito, backup verificable, revisión operativa y rollback; después repetir la auditoría hasta que el conjunto quede resuelto o se excluya formalmente del tráfico.
