# API Guide Go Migration

Servicio Go para la migración incremental de la API Guide TypeScript. Durante
la coexistencia, MongoDB continúa siendo la fuente de verdad y Node sigue siendo
la implementación de referencia para autenticación, Redis y escrituras.

## Requisitos

Las rutas nuevas de búsqueda y guardados están documentadas en [restaurant-search.md](docs/contract/restaurant-search.md) y [saved-restaurants.md](docs/contract/saved-restaurants.md).

- Go 1.21 o compatible.
- Node.js 20 o compatible para runners locales.
- Ruby 3 o compatible para validar referencias de OpenAPI con Psych.
- MongoDB accesible desde el proceso (local por defecto en `localhost:27017`).
- `curl` para comprobar los endpoints opcionalmente.

## Ejecutar en local

1. Instala las dependencias Go sin modificar el manifiesto:

   ```sh
   go mod download
   ```

2. Inicia MongoDB. Por ejemplo, con una base temporal:

   ```sh
   mkdir -p /tmp/api-guide-mongo
   mongod --dbpath /tmp/api-guide-mongo --bind_ip 127.0.0.1 --port 27017
   ```

3. Arranca la API en otra terminal:

   ```sh
   go run ./cmd/api
   ```

   El servidor escucha en `http://localhost:8080` por defecto.

También puedes compilar y ejecutar un binario:

```sh
mkdir -p bin
CGO_ENABLED=0 go build -buildvcs=false -o bin/api ./cmd/api
./bin/api
```

## Configuración

| Variable | Predeterminado | Descripción |
| --- | --- | --- |
| `PORT` | `8080` | Puerto HTTP entre 1 y 65535. |
| `MONGODB_URI` | `mongodb://localhost:27017` | URI de MongoDB. |
| `MONGODB_DATABASE` | `vegan_guide` | Base de datos usada por los repositorios. |
| `MONGODB_TIMEOUT` | `5s` | Timeout de dependencias MongoDB. |
| `SHUTDOWN_TIMEOUT` | `10s` | Tiempo máximo para apagado ordenado. |
| `JWT_SECRET` | vacío | Secreto HS256; necesario para habilitar auth. |
| `JWT_ISSUER` | `vegan-guide-api` | Emisor de tokens de acceso. |
| `JWT_AUDIENCE` | `vegan-guide-client` | Audiencia de tokens de acceso. |
| `JWT_ACCESS_TTL` | `15m` | Expiración del token de acceso. |
| `JWT_REFRESH_SECRET` | vacío | Secreto HS256 independiente; habilita refresh, logout y revocación. |
| `JWT_REFRESH_TTL` | `168h` | Expiración del refresh token. |
| `REDIS_ADDR` | `127.0.0.1:6379` | Redis usado para sesiones, revocación y administración de caché. |
| `GOOGLE_MAPS_API_KEY` | vacío | Habilita geocoding best-effort cuando un write trae `address` sin `location`. |
| `REDIS_PASSWORD` | vacío | Contraseña opcional de Redis. |
| `REDIS_DB` | `0` | Base numérica de Redis. |
| `CORS_ORIGINS` | localhost:3000 | Orígenes permitidos separados por coma. |
| `REQUIRE_HTTPS` | `false` | Rechaza requests que no lleguen por HTTPS. |
| `TRUST_PROXY_HEADERS` | `false` | Usa `X-Forwarded-*` sólo detrás de un proxy confiable. |
| `SECURE_COOKIES` | `false` | Marca la cookie JWT como `Secure`; obligatoria con `REQUIRE_HTTPS=true`. |
| `READ_CACHE_ENABLED` | `false` | Habilita read-through Redis público; mantener desactivado mientras Node siga escribiendo. |
| `MAX_BODY_BYTES` | `10485760` | Límite global del cuerpo HTTP. |
| `RATE_LIMIT_MAX` | `100` | Límite API por IP en 15 minutos; búsquedas, auth y registro usan 30/5/3 como Express. |

El rate limiter es local al proceso. Para múltiples réplicas debe sustituirse por
un almacén distribuido antes de usarlo como control global de producción.

Ejemplo:

```sh
PORT=8081 \
MONGODB_URI='mongodb://127.0.0.1:27017' \
MONGODB_DATABASE=vegan_guide_local \
JWT_SECRET='dev-only-change-me' \
JWT_REFRESH_SECRET='dev-only-refresh-change-me' \
REDIS_ADDR='127.0.0.1:6379' \
go run ./cmd/api
```

## Comprobaciones rápidas

```sh
curl -i http://localhost:8080/health
curl -i http://localhost:8080/health/ready
curl -i http://localhost:8080/health/deep
curl -i http://localhost:8080/api-docs/openapi.yaml
curl -i http://localhost:8080/api/v1/restaurants/<object-id>
```

`/health` confirma que el proceso está vivo. `/health/ready` además verifica la
conexión con MongoDB. `/health/deep` devuelve 200 si MongoDB está disponible y
503 con estado `degraded` si no lo está, además de uptime y memoria del proceso.
Sustituye `<object-id>` por un `_id` existente en la base.

Las superficies públicas migradas incluyen fichas por ID para el catálogo,
reviews por ID y listas/estadísticas de reviews para restaurantes, mercados y
recetas. Auth incluye registro, login, perfil protegido, refresh rotativo,
logout, revocación global y recuperación/reset de contraseña. Las escrituras de
catálogo, posts y reviews también están migradas; la comparación desplegada
Node/Go sigue siendo un gate operativo, no una prueba local.

Todos esos repositorios comparten un único cliente MongoDB creado por `cmd/api`;
el proceso lo desconecta una sola vez durante el apagado. Los constructores
basados en URI están deprecated y sólo se conservan temporalmente para
compatibilidad interna.

## Pruebas y calidad

```sh
GOCACHE=/private/tmp/api-guide-go-gocache CGO_ENABLED=0 go test ./...
GOCACHE=/private/tmp/api-guide-go-gocache CGO_ENABLED=0 go vet ./...
GOCACHE=/private/tmp/api-guide-go-gocache CGO_ENABLED=0 go build -buildvcs=false ./...
test -z "$(gofmt -l .)"
node --test scripts/*.test.mjs
ruby scripts/validate-openapi.rb
```

Para ejecutar todas las comprobaciones del proyecto en una sola orden:

```sh
sh scripts/verify-local.sh
```

El comparador de contratos y el runner de benchmark no requieren dependencias
adicionales:

```sh
node --test scripts/contract-compare.test.mjs scripts/http-benchmark.test.mjs
node scripts/http-benchmark.mjs http://localhost:8080 \
  /api/v1/restaurants/<object-id> 100 10
```

La creación de reviews para restaurantes, negocios, doctores, mercados, recetas,
profesiones y santuarios (incluidos los aliases `/add-review/:id`) está descrita
en [docs/contract/catalog-review-write.md](docs/contract/catalog-review-write.md).
El CRUD de recetas está descrito en
[docs/contract/recipe-write.md](docs/contract/recipe-write.md).
El CRUD de profesiones está descrito en
[docs/contract/profession-write.md](docs/contract/profession-write.md).
El CRUD de mercados está descrito en
[docs/contract/market-write.md](docs/contract/market-write.md).
El CRUD de doctores está descrito en
[docs/contract/doctor-write.md](docs/contract/doctor-write.md).
El CRUD de santuarios está descrito en
[docs/contract/sanctuary-write.md](docs/contract/sanctuary-write.md).
El CRUD de perfiles profesionales está descrito en
[docs/contract/professional-profile-write.md](docs/contract/professional-profile-write.md).
La recuperación y administración de usuarios está descrita en
[docs/contract/user-recovery-admin.md](docs/contract/user-recovery-admin.md).
El CRUD completo de catálogos y el reset de contraseña ya están implementados;
los gates de staging, canary y rollback siguen pendientes.

Consulta el [plan de migración](docs/migration-phases.md), los [checks de
implementación](docs/implementation-checks.md) y el [runbook de staging](docs/staging-runbook.md)
para la validación de paridad, canary y rollback.
El estado consolidado está en [docs/migration-status.md](docs/migration-status.md).

El contrato de auth avanzada está en [docs/contract/auth-advanced.md](docs/contract/auth-advanced.md).
El primer write migrado está documentado en [docs/contract/user-profile-write.md](docs/contract/user-profile-write.md).
La creación de restaurantes está documentada en [docs/contract/restaurant-create.md](docs/contract/restaurant-create.md).
Los votos de reviews están documentados en [docs/contract/review-helpful.md](docs/contract/review-helpful.md).
La reconciliación administrativa de esos votos está documentada en [docs/contract/reconcile-helpful.md](docs/contract/reconcile-helpful.md); es dry-run por defecto.

La invalidación de caché de esos votos está documentada en [docs/contract/cache-invalidation.md](docs/contract/cache-invalidation.md). Usa `SCAN` por lotes y no bloquea el write si Redis falla.

La administración de caché está documentada en [docs/contract/cache-admin.md](docs/contract/cache-admin.md): health público y estadísticas, flush, invalidación por patrón/tag y monitor protegido por admin.
La caché read-through pública de Go, con TTL, ETag/304 e invalidación tras writes, está documentada en [docs/contract/read-cache.md](docs/contract/read-cache.md).
Para comparar todos los contratos Node/Go de staging en un solo artefacto usa `node scripts/staging-gate.mjs "$NODE_BASE_URL" "$GO_BASE_URL" > staging-contract-matrix.json`.
El smoke local de auth y writes está documentado en [docs/local-smoke-runbook.md](docs/local-smoke-runbook.md). Con `SMOKE_ENABLE_WRITES=true` y un `SMOKE_RESTAURANT_ID` existente, verifica además guardados y el ciclo de vida de una reseña. `SMOKE_RECIPE_ID` habilita el flujo de guardado de receta. CI ejecuta la suite y los race tests sin desplegar la API.

La fase de infraestructura de datos está detallada en [cliente Mongo
compartido](docs/shared-mongo-phase.md).

No guardes credenciales ni archivos `.env` en el repositorio.

### Local password recovery email (optional)

Run a local SMTP capture service such as Mailpit, then configure `RESET_SMTP_ADDR=127.0.0.1:1025`. The sender defaults to `no-reply@localhost`; set `RESET_SMTP_FROM` to a local address if needed. The API rejects SMTP addresses outside loopback and does not support SMTP credentials. Without `RESET_SMTP_ADDR`, `POST /api/v1/users/forgot-password` responds 503 and does not store a reset token. The emailed one-time token is submitted with `password` to `PUT /api/v1/users/reset-password`.

### Postman local

La colección generada desde OpenAPI está en `postman/api-guide-local.postman_collection.json`. Impórtala en Postman Desktop y ajusta la variable de colección `baseUrl` al host/puerto local. Las requests usan IDs sintéticos y varias rutas protegidas o mutantes responderán 4xx si no se configura un usuario de prueba; usa solo la base temporal de desarrollo.
