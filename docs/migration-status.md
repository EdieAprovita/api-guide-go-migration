# Estado consolidado de la migración Express → Go

Actualizado: 2026-12-21

## Implementado y verificado localmente

- Cliente Mongo compartido y shutdown ordenado.
- Auth básica y avanzada: registro, login, JWT, refresh rotativo, logout,
  blacklist, revocación global, perfil y recuperación/reset.
- CRUD de catálogos y perfiles profesionales.
- Posts, likes, comentarios y ownership.
- Reviews, helpful/unhelpful, estadísticas, listados e invalidación Redis.
- Administración de usuarios y caché.
- Geocoding best-effort con timeout y sin bloquear escrituras.
- Hardening HTTP: headers, CORS allowlist, correlation ID, límite de cuerpo,
  rate limiting local, HTTPS configurable y cookies `Secure` configurables.
- `/api-docs` y `/api-docs/openapi.yaml` embebidos en el binario Go.

## Checks verdes

```sh
GOCACHE=/private/tmp/api-guide-go-gocache CGO_ENABLED=0 go test -count=1 ./...
GOCACHE=/private/tmp/api-guide-go-gocache CGO_ENABLED=0 go vet ./...
GOCACHE=/private/tmp/api-guide-go-gocache CGO_ENABLED=0 go build -buildvcs=false ./...
test -z "$(gofmt -l .)"
git diff --check
GOCACHE=/private/tmp/api-guide-go-race CGO_ENABLED=0 go test -race ./internal/httpapi ./internal/config
node --test --test-timeout=10000 scripts/contract-compare.test.mjs scripts/http-benchmark.test.mjs
```

Los tests HTTP que abren listeners locales deben ejecutarse fuera de un sandbox
que bloquee `listen`; en ese entorno la suite completa pasó.

## Gates todavía abiertos

1. Ejecutar comparación Node/Go contra URLs reales de staging con MongoDB y Redis
   reales, incluyendo headers, cookies, errores, ETag, auth y escrituras.
2. Medir p50/p95/p99, CPU, memoria, conexiones, cold start, costo y 5xx con la
   misma carga y región.
3. Validar cuota, latencia y resultados del geocoder Google real.
4. Probar entrega real del correo de recuperación con un proveedor autorizado.
5. Ejecutar backup, auditoría de ownership legacy de posts, canary, read-after-
   write, observación y rollback.
6. Decidir si el rate limiter local es suficiente para la topología o sustituirlo
   por un store distribuido.
7. Validar en staging la capa read-through de Go contra Express. Go ya usa Redis
   con claves `go:read:*`, TTL por dominio, ETag/304, métricas hit/miss e
   invalidación best-effort posterior a writes; no comparte claves con Node
   durante coexistencia. `READ_CACHE_ENABLED` queda desactivado por defecto y
   sólo se habilita tras aprobar el canary o retirar a Node como escritor.

No se debe retirar Node ni habilitar escrituras Go en producción mientras estos
gates permanezcan abiertos.

## Evidencia local adicional — 2026-12-22

- Matriz real Node/Go sobre MongoDB y Redis sintéticos: 46 casos de lectura, reviews y estadísticas; todos coinciden.
- Smoke HTTP público: health, metadata, catálogos, posts, reviews y estadísticas; 21 rutas con status coincidente.
- Registro, login, refresh y logout contra Redis compartido: `201/200/200` en ambos runtimes.
- Creación de restaurante y read-after-write contra Mongo compartido: `201/200` en ambos runtimes.
- Los procesos temporales se comprobaron detenidos al finalizar la sesión; no se tocaron datos fuera de `migration_parity`.
- Rate limiting local alineado por categoría con Express: API 100/15m, búsqueda 30/1m, auth 5/15m y registro 3/1h; runtime verificó 30 respuestas 200 y la 31ª como 429 en búsqueda.
- Read-through Redis habilitado explícitamente en test temporal: dos GET HTTP reales
  produjeron hit ratio `50%`; Redis tags/flush/invalidación también pasaron.
- El runner de staging descubre 13 fixtures y 46 casos contractuales; la validación
  de estructura pasó localmente y queda pendiente ejecutarlo contra URLs reales.
- Smoke end-to-end real con MongoDB/Redis temporales: health/readiness/deep,
  registro/login, Bearer/cookie, invalid login, post create/read/update/delete,
  refresh, logout y revoke-all: todos PASS.
- Read-through Redis local: hit/miss, ETag/304 e invalidación posterior a write verificados con tests HTTP; tags, flush y estadísticas verificados contra Redis temporal.
