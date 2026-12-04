# Plan de benchmark de Fase 2

Comparar Node y Go con la misma región, datos sintéticos, CPU, memoria,
concurrencia, límites de conexión y configuración equivalente a producción.

## Escenarios

1. ficha fría: primer `GET /api/v1/restaurants/{id}`;
2. ficha caliente: repetición con `ETag` y `If-None-Match`;
3. ObjectId inválido;
4. documento inexistente;
5. Mongo no disponible/readiness fallida;
6. lectura después de actualizar y borrar desde Node.

## Métricas y salida

- p50/p95/p99 de latencia;
- tasa 2xx/3xx/4xx/5xx;
- CPU, memoria, conexiones Mongo/Redis y arranque en frío;
- costo estimado por millón de solicitudes;
- comparación contra Node y el SLO vigente.

Umbral inicial: paridad de casos, cero 5xx nuevos bajo carga nominal y p95/p99
dentro de +10%/+15% de Node y del SLO aplicable, usando el límite más estricto.

El script heredado `scripts/performance-test.sh` no es válido como benchmark de
decisión porque fuerza `NODE_ENV=test`; debe adaptarse o sustituirse por un
runner que use configuración de producción y dependencias aisladas.

Para la paridad HTTP, usar:

```sh
node scripts/contract-compare.mjs "$NODE_BASE_URL" "$GO_BASE_URL" \
  docs/contract/restaurant-by-id-cases.json
```

El comparador ya tiene una prueba local con dos servidores HTTP simulados.
