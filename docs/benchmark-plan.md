# Plan de benchmark de Fase 2

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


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

El runner `scripts/http-benchmark.mjs` no requiere dependencias adicionales y
emite JSON con solicitudes, throughput, estados, errores y p50/p95/p99 para
adjuntarlo como artefacto de staging.

## Evidencia local — 2026-12-04

- El comparador HTTP pasó fuera del sandbox con 1 caso y 0 diferencias:
  `node --test --test-timeout=10000 scripts/contract-compare.test.mjs`.
- Línea base Go en caliente contra MongoDB local aislado, 200 solicitudes y
  concurrencia 10:
  - ficha de restaurante: `13,296.99 req/s`, p50 `1 ms`, p95 `1 ms`, p99 `2 ms`, 0 errores;
  - estadísticas de reviews: `13,361.84 req/s`, p50 `1 ms`, p95 `1 ms`, p99 `1 ms`, 0 errores.
- Esta medición es una referencia de desarrollo en localhost; no sustituye la
  comparación Node/Go en staging ni carga representativa.

## Evidencia local sintética — 2026-12-22

Se sembró una base temporal vacía con `scripts/seed-benchmark.mjs`: 10 000 restaurantes y 50 000 reseñas sintéticos. El script se niega a poblar una base que ya tenga documentos. No se usó `vegan_guide` ni el seeder de Express.

`explain("executionStats")` antes/después de los índices candidatos:

| Consulta | Antes | Después | Efecto |
| --- | ---: | ---: | --- |
| Búsqueda por radio | 2 431 documentos examinados y sort bloqueante | 136 examinados, sin sort | Mejora clara |
| Lista ordenada | 10 000 examinados y sort | 20 examinados, sin sort | Mejora clara |
| Reseñas por entidad | 5 documentos examinados | 5, sin sort | Mejora en ordenamiento |
| Nombre + cocina + radio | ~2 431 examinados | ~2 431 examinados | Las regex no aprovechan estos índices |

HTTP, 500 solicitudes por escenario y concurrencia 10, todas 200; el rate limit se configuró en 10 000 para que no limitara el ensayo:

| Escenario | p50 | p95 | p99 | Throughput |
| --- | ---: | ---: | ---: | ---: |
| Búsqueda por radio | 6.84 ms | 9.51 ms | 27.87 ms | 1 246.73 req/s |
| Nombre + cocina + radio | 10.59 ms | 14.51 ms | 55.29 ms | 812.80 req/s |
| Ficha | 1.02 ms | 2.24 ms | 10.65 ms | 6 373.40 req/s |

Una corrida previa con el rate limit predeterminado produjo 429 y se descartó. Estas cifras son una comprobación local sintética, no tráfico real, comparación Go/Node ni cumplimiento de SLO. Los filtros regex de texto siguen sin mejorar con esos índices; no se añadieron otros sin evidencia.

## Comparación local Go/Express — 2026-12-22

Ambos procesos atendieron el mismo `GET /api/v1/restaurants/{id}` contra MongoDB local y la misma base temporal con 10 000 restaurantes y 50 000 reseñas. Se enviaron 500 solicitudes por proceso con concurrencia 10; todas respondieron 200. Go corrió con `READ_CACHE_ENABLED=true`; Express usó su middleware de cache. Ambos compartieron Redis temporal aislado. Cada solicitud incluyó un valor `category` único en query: Express incluye ese filtro en su key de cache y Go incluye la query completa; el handler de ficha ignora el query, así cada request fue un miss y ambos consultaron Mongo. Go usó límite 10 000; Express corrió en desarrollo con `LOG_LEVEL=error` y `DISABLE_RATE_LIMIT=true`, por debajo de cualquier límite efectivo. CPU y memoria no se fijaron ni midieron.

| API | p50 | p95 | p99 | Throughput | Errores |
| --- | ---: | ---: | ---: | ---: | ---: |
| Go | 1.33 ms | 2.20 ms | 8.49 ms | 5 520.50 req/s | 0/500 |
| Express | 1.37 ms | 4.33 ms | 9.49 ms | 4 892.03 req/s | 0/500 |

En esta corrida sintética el servicio Go atendió alrededor de 1.13x el throughput y redujo p95 cerca de 49%. Es una medición de localhost para una sola ficha compartida; no acredita el perfil representativo de tráfico, el resto de operaciones, el coste de hardware ni un SLO de producción. El plan de medir contra tráfico representativo sigue abierto mientras el proyecto permanezca local y no haya un perfil autorizado.
