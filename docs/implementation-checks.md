# Checks de implementación

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


## Hardening HTTP

- [x] Aplicar headers de seguridad, CORS allowlist, correlation ID y límites de cuerpo.
- [x] Añadir rate limiting local configurable y excluir probes de salud.
- [x] Añadir enforcement HTTPS configurable detrás de proxy confiable.
- [x] Validar booleanos de seguridad y exigir cookies `Secure` cuando HTTPS está activo.
- [x] Limitar la memoria del estado local del rate limiter.
- [x] Cubrir headers, origen no permitido, HTTPS, tamaño de cuerpo y `429` con tests.
- [ ] Validar la allowlist y el límite de requests con la topología real de staging.

## Documentación de contrato

- [x] Servir `/api-docs` y `/api-docs/openapi.yaml` desde el binario Go.
- [x] Reutilizar el contrato OpenAPI de Express como referencia de coexistencia.
- [ ] Comparar el contrato servido por Go contra el contrato desplegado de Node.

## Fase actual — cliente Mongo compartido

- [x] Crear un cliente Mongo único con `internal/mongodb.NewClient`.
- [x] Inyectarlo en los diez repositorios de lectura desde `cmd/api/main.go`.
- [x] Cerrar el cliente una sola vez durante el shutdown del proceso.
- [x] Verificar inyección y colección con una prueba de regresión.
- [x] Ejecutar `go test -count=1`, `go vet`, `go build` y `gofmt`.
- [x] Validar `/health`, `/health/ready`, 400 por ObjectId inválido y 404 contra MongoDB local.
- [ ] Repetir comparación y carga contra Node en staging antes de retirar los constructores legacy.

## Fase 0 — Referencia y contrato

- [x] OpenAPI corregido para la ficha pública (`operationId`, `id`, seguridad y respuestas).
- [x] Matriz reproducible de casos en `docs/contract/restaurant-by-id-cases.json`.
- [x] Parser YAML y assertions del contrato ejecutados correctamente.
- [ ] Comparación HTTP contra Node con MongoDB/Redis reales en staging.
- [ ] Benchmark comparativo Node/Go en staging con p50/p95/p99, CPU, memoria y costo.
- [x] Línea base de puertos, probes, CI/CD y Cloud Run documentada.
- [x] Manifiestos `api-deployment.yaml`, `api-service.yaml` y `api-configmap.yaml`
  parseados correctamente.
- [x] Plan de benchmark con umbrales y escenarios definido.
- [x] Comparador HTTP Node/Go preparado y probado con servidores locales simulados.
- [x] Comparador HTTP ejecutado fuera del sandbox: 1 caso, 0 diferencias.
- [x] Runner `scripts/staging-gate.mjs` para ejecutar todos los fixtures y emitir un artefacto JSON.
- [x] Smoke `scripts/local-smoke.mjs` con health, auth Bearer/cookie, refresh/revoke y CRUD opcional de post propio.
- [x] Benchmark local Go ejecutado contra Mongo aislado: 200 solicitudes por ruta,
  concurrencia 10 y 0 errores.
- [x] Runbook reproducible de preflight, contrato, benchmark, canary y rollback en
  `docs/staging-runbook.md`.
- [x] Inventario de dominios, guards y orden de migración documentado.
- [x] Ficha pública de negocios añadida como segundo dominio de lectura.
- [x] Ficha pública de doctores añadida como tercer dominio de lectura.
- [x] Ficha pública de mercados añadida como cuarto dominio de lectura.
- [x] Ficha pública de recetas añadida como quinto dominio de lectura.
- [x] Ficha pública de profesiones añadida como sexto dominio de lectura.
- [x] Ficha pública de santuarios añadida como séptimo dominio de lectura.
- [x] Ficha pública de perfiles profesionales añadida como octavo dominio de lectura.
- [x] Ficha pública de posts añadida como noveno dominio de lectura.
- [x] Ficha pública de reviews añadida como décimo dominio de lectura.
- [x] Corrección Express: `getReviewById` usa el parámetro real `:id`.
- [x] Review sintética real: 200, 400, 404 y 304 verificados por HTTP.
- [x] Estadísticas de reviews de mercado implementadas con distribución 1–5 y redondeo a 2 decimales.
- [x] Contrato reproducible de estadísticas en `docs/contract/market-review-stats-cases.json`.
- [x] Prueba HTTP real aislada de estadísticas de mercados: 200 con promedio y
  distribución, 400 para ObjectId inválido y 404 para mercado ausente; fixtures
  eliminados al terminar.
- [x] Lista paginada de reviews de mercado implementada con filtros y orden seguro.
- [x] Contrato reproducible de reviews de mercado en `docs/contract/market-reviews-cases.json`.
- [x] Lista paginada de reviews de restaurante implementada con filtros, orden seguro
  y rama legacy `restaurant` en el repositorio Mongo.
- [x] Contrato reproducible de reviews de restaurante en
  `docs/contract/restaurant-reviews-cases.json`.
- [x] Pruebas unitarias de ruta para 200, 400, 404 y error de dependencia.
- [x] Prueba HTTP real aislada de reviews de restaurante contra MongoDB: 200 con
  paginación/rating/sort, 400 para ObjectId inválido y 404 para restaurante ausente;
  además se verificó un review que solo usa el campo legacy `restaurant`; fixtures
  eliminados al terminar.
- [x] Lista pública de reviews de recetas implementada con paginación, rating,
  orden seguro y contrato en `docs/contract/recipe-reviews-cases.json`.
- [x] Pruebas unitarias de reviews de recetas para 200, 400, 404 y errores de
  dependencias.
- [x] Prueba HTTP real aislada de reviews de recetas contra MongoDB: 200 con
  paginación/rating/sort, 400 para ObjectId inválido y 404 para receta ausente;
  fixtures eliminados al terminar.
- [x] Estadísticas de reviews de recetas implementadas con distribución 1–5 y
  redondeo compatible con el repositorio Mongo.
- [x] Contrato reproducible en `docs/contract/recipe-review-stats-cases.json`.
- [x] Pruebas unitarias de estadísticas para 200, 400, 404 y errores de dependencia.
- [x] Prueba HTTP real aislada de estadísticas de recetas contra MongoDB: promedio
  redondeado, distribución 1–5, 400 para ObjectId inválido y 404 para receta ausente;
  fixtures eliminados al terminar.
- [x] Estadísticas de reviews de restaurantes implementadas con distribución 1–5
  y contrato en `docs/contract/restaurant-review-stats-cases.json`.
- [x] Pruebas unitarias de estadísticas de restaurantes para 200, 400, 404 y
  errores de dependencia.
- [x] Prueba HTTP real aislada de estadísticas de restaurantes contra MongoDB:
  promedio redondeado, distribución 1–5, 400 para ObjectId inválido y 404 para
  restaurante ausente; fixtures eliminados al terminar.
- [x] Post sintético real: 200, 400, 404 y 304 verificados por HTTP.
- [x] Perfil profesional sintético real: 200, 400, 404 y 304 verificados por HTTP.

## Fase 1

- [x] Módulo Go reproducible.
- [x] Configuración con validación de puerto y duraciones.
- [x] Health, readiness y apagado ordenado.
- [x] Timeouts HTTP y de dependencia Mongo establecidos.
- [x] Repositorio MongoDB y repositorio fake para pruebas.
- [x] ObjectId inválido → 400.
- [x] Ficha inexistente → 404.
- [x] Ficha encontrada → 200 con envelope compatible.
- [x] `ETag` y `If-None-Match` → 304.
- Verificación local: `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`,
  `CGO_ENABLED=0 go build ./...` y `gofmt -l .` sin salida de error.
- Nota del entorno: `go test` con CGO habilitado aborta en este host por
  `dyld: missing LC_UUID`; no es un fallo de la lógica del proyecto.
- [ ] Comparación contra Express con Mongo/Redis reales en staging.
- [ ] Ensayo de enrutamiento y rollback.

## Fase 2 — Paridad local preparada

- [x] MongoDB local aislado respondió readiness correctamente.
- [x] Ficha sintética real: 200, 400, 404 y 304 verificados por HTTP.
- [x] Negocio sintético real: 200, 400, 404 y 304 verificados por HTTP.
- [x] Doctor sintético real: 200, 400, 404 y 304 verificados por HTTP.
- [x] Mercado sintético real: 200, 400, 404 y 304 verificados por HTTP.
- [x] Receta sintética real: 200, 400, 404 y 304 verificados por HTTP.
- [x] Profesión sintética real: 200, 400, 404 y 304 verificados por HTTP.
- [x] Santuario sintético real: 200, 400, 404 y 304 verificados por HTTP.
- [x] Ficha de santuario validada contra MongoDB real aislado: 200, 304 con ETag,
  400 para ObjectId inválido y 404 para documento ausente; fixture eliminado.
- [x] Documento sintético eliminado después de la prueba.
- [x] Contrato reproducible de recetas en `docs/contract/recipe-by-id-cases.json`.
- [x] Contrato reproducible de profesiones en `docs/contract/profession-by-id-cases.json`.
- [x] Contrato reproducible de santuarios en `docs/contract/sanctuary-by-id-cases.json`.
- [x] Contrato reproducible de perfiles profesionales en `docs/contract/professional-profile-by-id-cases.json`.
- [x] Contrato reproducible de posts en `docs/contract/post-by-id-cases.json`.
- [x] Contrato reproducible de reviews en `docs/contract/review-by-id-cases.json`.
- [ ] Ejecutar la misma matriz contra Node y Go en staging.
- [ ] Medir p95/p99 y decidir ampliación del piloto.

## Fases posteriores

- [ ] Paridad de carga y SLO.
- [ ] Lecturas de catálogo y reseñas.
- [ ] JWT, cookies, Redis y permisos.
- [ ] Escrituras con un único escritor.
- [ ] Retiro de Node tras observación.

## Fase actual — cliente Mongo compartido y contratos

- [x] `internal/mongodb.NewClient` crea el único cliente del proceso.
- [x] `cmd/api` inyecta ese cliente en los diez repositorios y desconecta una sola vez durante shutdown.
- [x] Los constructores URI-based legacy están marcados `Deprecated` y no tienen callers productivos.
- [x] Ownership del cliente y orden de shutdown documentados en `docs/shared-mongo-phase.md`.
- [x] Contratos de estadísticas de reviews de recetas y restaurantes documentan envelopes, errores, distribución 1–5 y ausencia de ETag.
- [x] El delta histórico de OpenAPI queda marcado como aplicado; la comparación real Node/Go en staging sigue pendiente.
- [x] Integración con MongoDB real aislado: `/health` 200, `/health/ready` 200, ficha pública 200/304, ObjectId inválido 400, documento ausente 404 y reviews 200; fixtures eliminados al terminar.

## Fase siguiente — deep health

- [x] Añadir `GET /health/deep` con estado saludable/degradado según MongoDB.
- [x] Mantener el mismo cliente Mongo compartido usado por readiness y catálogo.
- [x] Exponer uptime y memoria sin secretos ni datos de usuario.
- [x] Cubrir 200 y 503 con pruebas unitarias.
- [x] Validar 200/503 contra MongoDB real aislado; Mongo y la API temporales se detuvieron al terminar.

## Fase auth básica

- [x] Modelo y repositorio Mongo de usuarios con password excluido de respuestas.
- [x] Registro con validación de username/email/password y hash bcrypt.
- [x] Login con cookie HttpOnly y token de acceso HS256.
- [x] Middleware de perfil con Bearer/cookie y validación de issuer, audience y expiración.
- [x] Pruebas unitarias de token, registro, login, credenciales inválidas y perfil protegido.
- [x] Validar integración real: registro 201, login 200, perfil Bearer 200, perfil cookie 200 e invalid login 401; fixtures eliminados al terminar.
- [ ] Migrar refresh tokens, Redis, revocación y logout en una fase posterior.

## Fase auth avanzada — Redis y sesiones

- [x] Añadir refresh token HS256 con secreto separado y TTL configurable.
- [x] Persistir un único refresh por usuario en Redis y rotarlo al renovar.
- [x] Rechazar replay de refresh tokens y conservar las claves compatibles con Express.
- [x] Añadir blacklist de access tokens para logout.
- [x] Añadir revocación global por usuario durante 24 horas.
- [x] Añadir `POST /api/v1/auth/refresh-token`, `/logout` y `/revoke-all-tokens`.
- [x] Cubrir rotación, replay, blacklist y revocación con tests unitarios/HTTP.
- [x] Validar integración real con MongoDB y Redis temporales: registro/login 201/200,
  refresh 200, perfil 200, logout 200 seguido de perfil 401 y revoke-all 200 seguido de 401.
- [ ] Comparar Node/Go con Redis real en staging; la paridad de staging sigue pausada.

## Fase write 1 — actualización de perfil

- [x] Añadir `PUT /api/v1/users/profile` con ownership derivado del JWT.
- [x] Persistir sólo `username`, `firstName` y `lastName`; conservar campos omitidos.
- [x] Bloquear cuentas inactivas/eliminadas y rechazar explícitamente valores `null`.
- [x] Crear índices únicos de `username` y `email` al iniciar el repositorio de usuarios.
- [x] Rechazar payload desconocido y nombres fuera de 2–50 caracteres.
- [x] Traducir usuario inexistente y username duplicado a errores HTTP deterministas.
- [x] Cubrir handler con fake repository y MongoDB real aislado.
- [ ] Comparar el contrato de escritura contra Node en staging antes de habilitar tráfico Go.

## Fase write 2 — creación de restaurantes

- [x] Añadir `POST /api/v1/restaurants` protegido por JWT Bearer/cookie.
- [x] Derivar `author` exclusivamente del JWT y aplicar validación estricta de payload.
- [x] Persistir timestamps/defaults y traducir `11000` a `409`.
- [x] Crear índice único de `restaurantName` al arrancar.
- [x] Cubrir tests unitarios, contrato y MongoDB HTTP real: `201`, `409`, `400`.
- [ ] Validar geocoding y paridad Node/Go en staging; no se habilita tráfico Go todavía.

## Fase write 3 — helpful/unhelpful de reviews

- [x] Añadir `POST` y `DELETE /api/v1/reviews/:id/helpful` con Bearer/cookie JWT.
- [x] Derivar el usuario del JWT y validar ambos ObjectId.
- [x] Usar `$addToSet`/`$pull` y actualizar `helpfulCount` atómicamente.
- [x] Mapear review ausente `404`, duplicate POST `409` y delete sin voto `404`.
- [x] Cubrir handlers con tests focalizados.
- [x] Integrar invalidación de caché Redis con `SCAN` por lotes, sin `KEYS`.
- [x] Mantener el write exitoso aunque falle Redis y registrar el error.
- [x] Verificar patrones y errores con tests unitarios y eliminación real contra Redis temporal.
- [ ] Validar paridad Node/Go en staging.

## Fase data repair — reconciliación helpfulCount

- [x] Añadir `cmd/reconcile-reviews` con dry-run por defecto y `-apply` opt-in.
- [x] Normalizar `helpfulVotes` ausente/null y derivar `helpfulCount` del array.
- [x] Reportar `scanned`, `divergent` y `updated` en JSON.
- [x] Validar idempotencia en MongoDB temporal: dry-run no escribe, apply corrige 4,
  segundo apply corrige 0.
- [ ] Ejecutar sólo con backup y aprobación operativa en un entorno real.

## Fase write 4 — creación de posts

- [x] Añadir `POST /api/v1/posts` con Bearer/cookie JWT.
- [x] Derivar `username` exclusivamente del `sub` del JWT; aceptar el campo legado sólo para ignorarlo.
- [x] Validar `text`, `name`, `avatar`, `null`, límites Unicode y campos desconocidos.
- [x] Comprobar usuario existente, activo y no eliminado.
- [x] Inicializar `likes` y `comments` y persistir `_id` y timestamps en Mongo.
- [x] Cubrir handler con tests de autorización, payload, cookie y errores de dependencia.
- [x] Ejecutar `go test`, `go vet`, `go build`, `gofmt` y `git diff --check`.
- [x] Validar creación y lectura posterior contra MongoDB temporal por HTTP: registro 201, login 200, creación 201, lectura 200, autoría derivada del JWT y rechazo de campo desconocido 400.
- [ ] Comparar Node/Go en staging; Node continúa siendo escritor principal.
- [ ] Habilitar tráfico Go sólo tras gates de staging, backup y rollback.

## Fase write 9 — eliminación de posts

- [x] Añadir `DELETE /api/v1/posts/{id}` con Bearer/cookie JWT.
- [x] Derivar ownership del JWT y mapear propietario ajeno a `403`.
- [x] Ejecutar borrado Mongo atómico por `_id` y `username`.
- [x] Mapear ID inválido `400`, usuario inactivo `401`, post ausente `404` y error de dependencia `500`.
- [x] Cubrir handler con tests focalizados y ejecutar suite, vet, build, formato y diff check del código.
- [x] Validar delete contra MongoDB temporal por HTTP: propietario ajeno `403`, delete `200` y lectura posterior `404`.
- [ ] Comparar Node/Go en staging; Node continúa siendo escritor principal.

## Fase write 8 — actualización de posts

- [x] Añadir `PUT /api/v1/posts/{id}` con Bearer/cookie JWT.
- [x] Derivar ownership del JWT y mapear propietario ajeno a `403`.
- [x] Validar payload parcial, límites Unicode, `null`, campos desconocidos y campos omitidos.
- [x] Preservar `likes`/`comments` y actualizar timestamps en Mongo atómicamente.
- [x] Cubrir handler con tests focalizados y ejecutar suite, vet, build, formato y diff check del código.
- [x] Validar update contra MongoDB temporal por HTTP: `200`, preservación de campos, `403` y lectura posterior.
- [ ] Comparar Node/Go en staging; Node continúa siendo escritor principal.
## Gate operativo

No habilitar tráfico Go como escritor hasta completar paridad Node/Go, backup, canary y rollback.
## Fase write 5 — like de posts

- [x] Añadir `POST /api/v1/posts/like/{id}` con Bearer/cookie JWT.
- [x] Derivar el usuario del JWT y bloquear cuentas inexistentes, inactivas o eliminadas.
- [x] Usar `$addToSet` para impedir likes duplicados de forma atómica.
- [x] Mapear ID inválido `400`, post ausente `404`, duplicado `409` y error de dependencia `500`.
- [x] Cubrir handler con tests focalizados y ejecutar suite, vet, build, formato y diff check.
- [x] Validar el like contra MongoDB temporal por HTTP: like 200, repetición 409 y lectura posterior con un único like.
- [ ] Comparar Node/Go en staging; Node continúa siendo escritor principal.

## Fase write 6 — unlike de posts

- [x] Añadir `POST /api/v1/posts/unlike/{id}` con Bearer/cookie JWT.
- [x] Derivar el usuario del JWT y bloquear cuentas inexistentes, inactivas o eliminadas.
- [x] Usar `$pull` atómico filtrado por usuario.
- [x] Mapear ID inválido `400`, post ausente o voto ausente `404` y error de dependencia `500`.
- [x] Cubrir handler con tests focalizados y ejecutar suite, vet, build, formato y diff check.
- [x] Validar el unlike contra MongoDB temporal por HTTP y comprobar lectura posterior.
- [ ] Comparar Node/Go en staging; Node continúa siendo escritor principal.

## Fase write 7 — comentarios de posts

- [x] Añadir `POST /api/v1/posts/comment/{id}` con Bearer/cookie JWT.
- [x] Derivar el usuario del JWT y bloquear cuentas inexistentes, inactivas o eliminadas.
- [x] Validar texto, metadatos, límites Unicode, `null` y campos desconocidos.
- [x] Generar `_id`/fecha y persistir el comentario con `$push` atómico.
- [x] Mapear ID/payload inválido `400`, post ausente `404` y error de dependencia `500`.
- [x] Cubrir handler con tests focalizados y ejecutar suite, vet, build, formato y diff check.
- [x] Validar comentario contra MongoDB temporal por HTTP y comprobar lectura posterior.
- [ ] Comparar Node/Go en staging; Node continúa siendo escritor principal.
- [ ] Habilitar tráfico Go sólo tras gates de staging, backup y rollback.

- [x] Añadir `PUT /api/v1/users/profile/:id` con ownership derivado del JWT y autorización admin para otro usuario.
- [x] Cubrir propietario, usuario ajeno y administrador con tests focalizados.
- [x] Ejecutar integración HTTP Mongo real del perfil por ID: propietario `200`, ajeno `403`, admin `200` e ID inválido `400`.
- [ ] Ejecutar paridad Node/Go del perfil por ID en staging.
- [x] Migrar health, stats, flush, invalidación por patrón/tag y monitor con admin y Redis real.
- [x] Persistir índices de tags en Redis para que sobrevivan al reinicio del proceso.
- [x] Añadir read-through Redis para GET públicos con TTL por dominio, ETag/304,
  métricas hit/miss e invalidación best-effort después de writes.
- [ ] Comparar la superficie cache completa contra Express en staging.
- [x] Añadir geocoding Google best-effort para cinco dominios de escritura, sin bloquear Mongo cuando el proveedor falla.
- [x] Probar cliente geocoding con servidor HTTP fake y write de restaurante con coordenadas derivadas.
- [x] Alinear rutas administrativas de usuarios/caché con Express: token ausente `401`, usuario no admin `403`.
- [ ] Verificar Google Maps real, cuota y latencia en staging.
