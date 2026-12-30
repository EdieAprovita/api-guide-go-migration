# Estado de ejecución del plan

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


Actualizado: 2026-12-28. Fuente del orden y criterios: [plan-mejoras-local.md](plan-mejoras-local.md).

## Verificación consolidada — 2026-12-28

- `sh scripts/verify-local.sh` completó correctamente fuera del sandbox. Incluye `gofmt`, `go vet ./...`, `go test ./...`, `go build ./...`, pruebas Node y validación OpenAPI. Usó cachés temporales.
- `GOCACHE=/private/tmp/api-guide-go-race-cache GOMODCACHE=/private/tmp/api-guide-go-modcache GOFLAGS=-buildvcs=false go test -race ./...` pasó en todos los paquetes.
- La ejecución inicial dentro del sandbox no pudo descargar un módulo faltante y los tests con listeners recibieron `EPERM`. La repetición autorizada fuera del sandbox pasó. No fue una falla de la aplicación.
- La colección [Postman](../postman/api-guide-local.postman_collection.json) contiene 108 requests generadas desde OpenAPI. La pasada de 108 sin 5xx es un smoke de superficie. Varias requests usan IDs sintéticos o payloads incompletos y esperan 4xx. No demuestra éxito funcional de cada operación. [local-smoke.mjs](../scripts/local-smoke.mjs) cubre flujos de auth, posts, guardados y reviews con writes opt-in e IDs locales existentes.
- SMTP de recuperación es loopback-only y asíncrono. Un cierre abrupto puede perder un envío en cola. El lock de reset/login coordina una sola instancia local, no varias réplicas. Son límites conocidos del alcance local. El proveedor SMTP externo y la coordinación multi-instancia no están implementados.
- Los gates de staging y producción permanecen fuera del cierre local. Incluyen paridad desplegada, proveedor de geocoding real, canary y rollback.

## Fase 1 — Línea base local y contrato

- [x] Añadir `scripts/verify-local.sh` con formato, vet, tests, build, runners Node y validación OpenAPI.
- [x] Usar una caché Go temporal cuando `GOCACHE` no se define y desactivar VCS stamping para reproducir builds en este checkout.
- [x] Añadir comprobación OpenAPI de parseo YAML, versión 3.0, forma de respuestas y referencias locales. Añadir prueba negativa de referencia rota.
- [x] Definir `components.responses.ErrorResponse` y corregir el servidor de `/health*`.
- [x] Añadir workflow GitHub Actions de CI para PR, push a `main` y ejecución manual. Corre la suite local y race tests, sin CD ni despliegue.
- [x] Suite local: `go vet`, `go test`, `go build`, seis pruebas Node y OpenAPI pasan. La prueba Go de geocoding necesitó permiso de loopback fuera del sandbox.

## Fase 2 — Cuenta y aislamiento

- [x] Flush Redis borra `go:read:*` y `cache:tags:*`; preserva sesiones y claves con nombres de otros servicios.
- [x] Refresh rota mediante Lua compare-and-set. Las pruebas concurrentes permiten una sola rotación.
- [x] Revoke avanza una versión de sesión atómicamente con la eliminación del refresh. Un login posterior funciona sin volver válidos los tokens anteriores.
- [x] La edición de perfiles filtra por `_id` y propietario BSON.
- [x] El reset consume el token y cambia la contraseña en una única actualización Mongo; también revoca las sesiones del usuario.
- [x] La revocación de sesiones ocurre antes de consumir el reset; si Redis falla, la contraseña no cambia y el token de reset queda utilizable para reintentar.
- [x] Recuperación SMTP local terminada y verificada contra un capturador SMTP de loopback; configuración remota rechazada.
- [x] Pruebas dirigidas de auth/http y prueba con Redis temporal aislado pasan con race detector.
- [x] Las versiones de sesión revocadas se conservan sin TTL: los refresh pueden emitir JWT nuevos con la versión vigente; expirar la clave podría invalidar tokens activos o restaurar la versión inicial. Queda una clave por usuario revocado.

## Fases 3–5 — Estado

- [x] El detalle de restaurante toma `rating` y `numReviews` de la agregación usada por `/reviews/stats`.
- [x] `http.Server.Shutdown` se espera antes de desconectar clientes; prueba HTTP con petición activa confirma el drenado bajo `-race`.
- [x] `/restaurants/search` mantiene separado el listado legacy, filtra por nombre/cocina o radio, y pagina con orden estable.
- [x] Ficha, listado y búsqueda de restaurantes calculan `rating`/`numReviews` desde la colección de reseñas; un test Mongo cubre alta, cambio y baja de reseñas.
- [x] Índices `2dsphere` para restaurantes, negocios, doctores, mercados, profesiones y santuarios. Validación GeoJSON común exige `Point`, exactamente dos coordenadas y rangos WGS84.
- [x] Auditoría de solo lectura a la base local `vegan_guide`: las seis colecciones tenían cero documentos. Arranque real, `/health/deep` y presencia de los seis índices confirmados.
- [x] Búsqueda por radio y creación de índices probadas con Mongo temporal y `-race`.
- [x] Guardados idempotentes de restaurantes y recetas, aislados por usuario, con pruebas HTTP y Mongo.
- [x] Reportes de reseñas con unicidad, cola administrativa e historial. Prueba HTTP+Mongo valida reporte, duplicado 409, listado admin, resolución e historial con `-race`.
- [ ] Índices de consultas restantes: agregar solo tras revisar un workload real con `explain`; no se inventaron reglas de unicidad para catálogos.
- [x] Benchmark Go/Express local sobre dataset sintético y endpoint compartido; ver `docs/benchmark-plan.md`.
- [ ] Medición con perfil representativo de producción; la app continúa local y no hay datos de tráfico autorizados.
- [x] Recuperación SMTP local terminada y verificada contra un capturador SMTP de loopback; configuración remota rechazada.

## Fase 2 — decisión sobre versiones de sesión

- [x] Las versiones revocadas se conservan sin TTL para evitar que tokens viejos revivan. No es seguro expirarlas mientras refresh pueda seguir emitiendo JWT con esa versión. Se conserva una clave por usuario revocado.

## Agentes y skills

- Los seis perfiles personalizados existen en `.codex/agents/`.
- Se usaron agentes de análisis de skills, auditoría/revisión de fases 1–2 y auditorías de datos/operación, descubrimiento y producto para las fases 3–5. Trabajaron en lectura; los cambios los hizo un solo editor.
- La asignación global de skills queda en [agent-skills.md](agent-skills.md).
- Los perfiles TOML se pueden seleccionar en sesiones Codex compatibles; crear esos archivos no inicia procesos persistentes por sí solo.

## Actualización de cierre — 2026-12-22

- Se evaluaron índices con `explain` sobre una base temporal sintética de 10 000 restaurantes y 50 000 reseñas. Los índices para listado ordenado y radio redujeron documentos examinados y eliminaron el sort bloqueante; el índice de reseñas por entidad elimina el sort. Detalle en [benchmark-plan.md](benchmark-plan.md).
- La prueba HTTP sintética completó 500 solicitudes por escenario con concurrencia 10 y cero errores. La comparación local con Express se añadió abajo; no equivale a una línea base representativa de producción.
- Los índices quedaron declarados en el arranque de los repositorios Mongo para que `EnsureIndexes` los cree de forma idempotente.
- SMTP loopback implementado y verificado; esta sesión recibió aprobación explícita para ese envío local.

## Verificación final de endpoints y recuperación — 2026-12-22

- SMTP de reset implementado únicamente para loopback; `RESET_SMTP_ADDR` vacío deja el endpoint en 503 antes de guardar token. Se probó la entrega con capturador local, reset one-shot, login nuevo y rechazo de la clave anterior.
- Corregido el hash almacenado del reset: ahora se calcula sobre la representación hexadecimal que recibe el endpoint de reset. El ciclo real demostró que el comportamiento previo impedía consumir el token enviado.
- Colección Postman derivada de OpenAPI disponible en [api-guide-local.postman_collection.json](../postman/api-guide-local.postman_collection.json), 108 solicitudes. La colección se abrió con Postman Desktop; la lectura visual de la interfaz no está disponible en esta sesión.
- Se ejecutaron las 108 solicitudes desde un runner local compatible con la colección: 108 respuestas sin 5xx. Eso es un smoke de superficie de rutas; no sustituye todos los casos de éxito con fixtures específicos.
- Continúa pendiente la comparación de rendimiento Go/Express con perfil representativo. No hay un dataset de tráfico representativo local; no se presentan las cifras sintéticas como baseline de producción.

## Cierre ampliado — seguridad y comparación local

- El reset valida el token antes de calcular bcrypt y vuelve a validar bajo un `RWMutex` de proceso. Registro/login comparten el lock de lectura; reset serializa revocación y consumo Mongo para impedir que un login con la clave anterior emita una sesión nueva entre ambas operaciones. Esto coordina una única instancia local; no es una garantía entre varias réplicas.
- Bench Go/Express realizado sobre un endpoint y una base sintética compartida; cifras y límites en [benchmark-plan.md](benchmark-plan.md). La comparación representativa de producción queda fuera del alcance local actual.
