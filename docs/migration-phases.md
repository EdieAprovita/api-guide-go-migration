# Fases de implementación

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


> Este documento conserva notas históricas por fase. Las frases de “pendiente” describen el estado al registrar cada fase y no se actualizan automáticamente. Para el estado vigente, evidencia local y gates fuera de alcance consulta [estado-plan-mejoras.md](estado-plan-mejoras.md).

## Fase 4AG — recuperación y administración de usuarios
Se añadieron recuperación segura de contraseña, reset de un solo uso, logout legacy y rutas administrativas. Los tokens de reset se almacenan como hash y las respuestas no revelan existencia de cuentas. La entrega SMTP local por loopback se implementó y verificó posteriormente. La entrega por proveedor externo y la paridad en staging siguen pendientes y fuera del alcance local actual.

## Fase 4AF — CRUD de perfiles profesionales
Se migró el CRUD de perfiles profesionales con guards de rol profesional y administrador, autoría `user` derivada del JWT y persistencia de los arrays anidados. La cobertura unitaria queda verde; falta el flujo HTTP real y la paridad desplegada.

## Fase 4AE — CRUD de santuarios
Se migró el CRUD de santuarios con autenticación, guardas de administrador y persistencia de campos anidados. La ubicación explícita se conserva; el geocoding externo permanece como gate de staging. La cobertura unitaria está verde.

## Fase 4AD — CRUD de doctores
Se migró el CRUD de doctores con JWT, guardas de administrador y autoría canónica. La ubicación explícita se conserva; el geocoding externo de Express requiere una prueba de staging con la clave correspondiente. La cobertura unitaria está verde.

## Fase 4AC — CRUD de mercados
Se migró el CRUD de mercados con autenticación y autorización equivalente a Express. La autoría se deriva del JWT, y las respuestas conservan estados y mensajes principales. La cobertura unitaria queda verde; la integración desplegada sigue pendiente.

## Fase 4AB — CRUD de profesiones
Se migró el CRUD de profesiones con autenticación, autoría derivada del JWT y guardas de administrador para update/delete. Se conservan los mensajes y estados principales de Express. La cobertura unitaria está verde; falta integración HTTP con Mongo real y paridad desplegada.

## Fase 4AA — CRUD de recetas
Se migró el CRUD de recetas. La escritura se autentica con JWT/cookie, deriva la autoría del token y protege update/delete con admin. El contrato de Express se conserva en los estados `201`, `200` y `204` sin body; los campos desconocidos y la autoría enviada por el cliente se rechazan como endurecimiento de seguridad. La verificación unitaria está cubierta; queda la secuencia HTTP contra Mongo real y la comparación Node/Go en staging.

## Fase 4Z — creación de reviews de catálogo
Se completó el write común para doctores, mercados, recetas, profesiones y santuarios. Las rutas estándar y los aliases legacy usan JWT/cookie, validan usuario activo y entidad existente, derivan la autoría del token, persisten `entityType/entity` y responden con el envelope de Express. Profesiones conserva deliberadamente `entityType: Business`, porque ese es el contrato actual del controlador TypeScript. La validación unitaria cubre las cinco superficies; la integración Mongo/Redis y la comparación Node/Go siguen siendo gates de staging.

## Fase 4R — listado público de restaurantes

El piloto Go ahora expone `GET /api/v1/restaurants` con el envelope público de
Express, validación de parámetros geoespaciales/paginación y lectura Mongo
compartida. La prueba local cubre 200, 400 y fallo de dependencia. La
comparación contra Node desplegado sigue siendo un gate de staging; no se
habilita tráfico de escritura adicional.

## Fase 4S — restaurantes top-rated

Se implementó `GET /api/v1/restaurants/top-rated` sobre el repositorio de
reviews: filtra restaurantes con rating mínimo 4, ordena por rating/helpfulCount/
createdAt y limita a 10 resultados. La query se valida igual que Express, pero
no se aplica al resultado porque el controlador Node actual tampoco la usa.
La integración Mongo real pasó; queda comparar el `author` poblado en staging.

## Fase 4T — listado público de mercados

Se añadió el listado de mercados sin introducir filtros o paginación que Express
no utiliza. El handler acepta `/api/v1/markets` y `/api/v1/markets/`, devuelve el
envelope observado y usa el cliente Mongo compartido.

## Fase 4U — listado público de doctores

Se añadió el listado público de doctores con las variantes con y sin slash,
lectura Mongo compartida y el envelope observado en Express. No se añadieron
filtros ni paginación porque el controlador Node actual tampoco los aplica.

## Fase 4V — listados restantes de catálogo

Se añadieron los listados públicos de negocios, recetas, profesiones, santuarios
y perfiles profesionales. Se preservaron las respuestas especiales de Express:
recipes no incluye `message` y professionalProfile conserva el mensaje legado
`Professions fetched successfully`. Falta la prueba HTTP real de estas cinco
colecciones y la comparación Node/Go en staging.

## Fase 0 — Referencia y contrato (parcialmente implementada)

- Capturar respuestas reales de Express para `GET /api/v1/restaurants/:id`.
- Corregir el delta OpenAPI antes de generar clientes.
- Confirmar colección, índices, despliegue, SLO y estrategia de vuelta.
- Salida disponible: contrato OpenAPI corregido y matriz reproducible; queda
  pendiente ejecutarla contra Node y Go con dependencias reales aisladas.

## Fase 1 — Piloto Go (implementada como base)

- Crear módulo Go con `net/http` y MongoDB Driver v2.
- Añadir `/health`, `/health/ready`, apagado ordenado y configuración validada.
- Implementar la lectura pública por ID con repositorio Mongo intercambiable.
- Mantener envelope, errores, `ETag` y `If-None-Match` explícitos.
- Checks: `go test ./...`, `go vet ./...`, `gofmt -l .`, `go build ./...`.

## Fase 2 — Paridad y ensayo

- Ejecutar la misma batería contra Node y Go en staging.
- La integración local del piloto ya fue verificada con MongoDB real aislado:
  health/readiness, 200, 400, 404 y 304.
- El segundo dominio de lectura, `GET /api/v1/businesses/{id}`, ya tiene handler,
  repositorio Mongo y pruebas de contrato locales.
- El tercer dominio de lectura, `GET /api/v1/doctors/{id}`, ya tiene handler,
  repositorio Mongo y pruebas de contrato locales.
- El cuarto dominio de lectura, `GET /api/v1/markets/{id}`, ya tiene handler,
  repositorio Mongo y pruebas de contrato locales.
- El quinto dominio de lectura, `GET /api/v1/recipes/{id}`, ya tiene handler,
  repositorio Mongo, fixture de contrato y prueba HTTP real con Mongo aislado.
- El sexto dominio de lectura, `GET /api/v1/professions/{id}`, ya tiene handler,
  repositorio Mongo, fixture de contrato y prueba HTTP real con Mongo aislado.
- El séptimo dominio de lectura, `GET /api/v1/sanctuaries/{id}`, ya tiene handler,
  repositorio Mongo y fixture de contrato; queda validar HTTP con Mongo aislado.
- El octavo dominio de lectura, `GET /api/v1/professionalProfile/{id}`, ya tiene
  handler, repositorio Mongo, fixture de contrato y prueba HTTP real con Mongo aislado.
- El noveno dominio de lectura, `GET /api/v1/posts/{id}`, ya tiene handler,
  repositorio Mongo, fixture de contrato y prueba HTTP real con Mongo aislado.
- El décimo dominio de lectura, `GET /api/v1/reviews/{id}`, ya tiene handler,
  repositorio Mongo, fixture de contrato y prueba HTTP real con Mongo aislado.
- La primera lectura agregada de reseñas, `GET /api/v1/markets/{id}/reviews/stats`,
  ya tiene agregación Mongo, prueba unitaria y validación HTTP real aislada para
  200, 400 y 404.
- La lista pública `GET /api/v1/markets/{id}/reviews` ya tiene paginación,
  filtros, orden seguro y prueba HTTP real con Mongo aislado.
- Medir p95/p99, 5xx, CPU, memoria, conexiones, latencia Mongo, arranque en frío y costo.
- Verificar caché fría/caliente, actualización/borrado desde Node y vuelta a Node.
- El comparador HTTP pasó con servidores locales simulados y se obtuvo una línea
  base Go en caliente contra Mongo aislado; faltan Node/Go reales en staging.
- El runbook de staging ya define preflight, gates, canary al 1% y rollback sin
  cambiar el modelo de un único escritor.
- Avanzar solo con paridad, cero 5xx nuevos y límites del plan.

## Fase 3 — Lecturas por dominios

- Mover catálogo y reseñas por grupos de rutas, una superficie a la vez.
- Mantener Mongo como fuente de verdad y un solo escritor durante coexistencia.
- La lista pública `GET /api/v1/restaurants/{restaurantId}/reviews` ya tiene
  paginación, rating, orden seguro y compatibilidad con el campo legacy
  `restaurant`; la prueba HTTP real con Mongo aislado pasó para 200, 400, 404,
  paginación, filtro por rating y un documento que solo usa `restaurant`.
- La lista pública `GET /api/v1/recipes/{id}/reviews` ya tiene handler Go,
  repositorio Mongo, contrato reproducible, pruebas unitarias y prueba HTTP real
  con Mongo aislado para 200, 400, 404, paginación y rating.
- Las estadísticas públicas `GET /api/v1/recipes/{id}/reviews/stats` ya tienen
  handler Go, agregación Mongo, contrato, pruebas unitarias y prueba HTTP real
  con Mongo aislado para 200, 400 y 404.
- Las estadísticas públicas `GET /api/v1/restaurants/{restaurantId}/reviews/stats`
  ya tienen handler Go, agregación Mongo, contrato, pruebas unitarias y prueba
  HTTP real con Mongo aislado para 200, 400 y 404.

## Fase 4 — Escrituras y autenticación

- Normalizar expiraciones JWT/Redis y probar cookies, renovación, revocación, roles y contraseñas existentes.
- Migrar escrituras después de congelar invariantes y permisos.

## Fase 1A — Cliente Mongo compartido y cierre de contratos

- [x] Crear un único `*mongo.Client` en `cmd/api` mediante `internal/mongodb.NewClient`.
- [x] Inyectar el cliente en los diez repositorios y centralizar `Disconnect` en el shutdown del proceso.
- [x] Marcar constructores URI-based legacy como `Deprecated` para impedir nuevos usos accidentales.
- [x] Documentar ownership, readiness y orden de cierre en `docs/shared-mongo-phase.md`.
- [x] Completar los contratos de estadísticas de reviews y aclarar el estado del delta OpenAPI.
- [x] Validar el flujo completo con MongoDB aislado y tráfico HTTP real antes de pasar a auth/escrituras: health/readiness 200, ficha 200/304/400/404 y reviews 200.

## Fase 1B — Deep health

- [x] Implementar `GET /health/deep` con 200 cuando Mongo responde y 503 cuando está degradado.
- [x] Conservar el contrato Express de `status`, `timestamp`, `uptime`, `services.mongodb` y `memory`.
- [x] Añadir pruebas unitarias de estados saludable y degradado.
- [x] Completar la matriz HTTP real local antes de iniciar auth: `/health/deep` 200 con Mongo y 503 tras detenerlo.

## Fase 4A — Auth básica

- [x] Añadir usuarios Mongo, bcrypt y validación de registro.
- [x] Añadir login con JWT HS256 compatible en claims principales con Express.
- [x] Añadir perfil protegido por Bearer/cookie.
- [x] Dejar refresh, Redis, revocación, logout y reset explícitamente fuera del slice.
- [x] Ejecutar integración HTTP real con Mongo aislado: registro 201, login 200, perfil Bearer/cookie 200 e invalid login 401.

## Fase 4B — Auth avanzada con Redis

- [x] Refresh token rotativo con `JWT_REFRESH_SECRET` y TTL de 7 días.
- [x] Redis compartido para `refresh_token`, blacklist y revocación global.
- [x] Endpoints `refresh-token`, `logout` y `revoke-all-tokens`.
- [x] Tests unitarios y flujo HTTP real con MongoDB/Redis temporales.
- [ ] Paridad Node/Go en staging y comparación de observabilidad; sigue pausada por instrucción.

## Fase 4C — Primer write: perfil de usuario

- [x] Migrar `PUT /api/v1/users/profile` con autorización por propietario.
- [x] Añadir actualización Mongo parcial y respuesta sanitizada.
- [x] Probar registro, actualización, lectura posterior y payload inválido con Mongo real.
- [ ] Validar paridad Node/Go en staging; Node continúa siendo escritor principal.

## Fase 4D — Write de restaurantes

- [x] Migrar `POST /api/v1/restaurants` con autoría derivada del JWT.
- [x] Añadir defaults, timestamps, índice único y conflicto determinista.
- [x] Probar creación, duplicado y validación contra MongoDB real.
- [ ] Resolver geocoding y validar paridad en staging antes de mover tráfico.

## Fase 4E — Votos helpful de reviews

- [x] Migrar `POST/DELETE /api/v1/reviews/:id/helpful` con operaciones Mongo atómicas.
- [x] Cubrir autorización, duplicate vote, missing vote e IDs inválidos.
- [x] Integrar invalidación de caché Redis con los cinco patrones del contrato Express.
- [x] Usar `SCAN` por lotes de 100 y no bloquear Redis con `KEYS`.
- [x] Mantener la respuesta del write aunque la invalidación falle.
- [x] Validar unitariamente y contra Redis local temporal.
- [ ] Validar paridad Node/Go en staging.

## Fase 5 — Mejoras separadas

- Búsqueda geoespacial con radio acotado, orden determinista y paginación por cursor.
- Revisar índices, documentos legacy de reseñas y política de upgrade de MongoDB sin mezclarlo con el port.

## Fase 4K — creación de posts

- [x] Migrar `POST /api/v1/posts` con Bearer/cookie JWT.
- [x] Derivar la autoría del JWT y aceptar `username` legado sólo para ignorarlo.
- [x] Validar payload, inicializar arrays y persistir timestamps en MongoDB.
- [x] Verificar creación y lectura posterior contra MongoDB temporal por HTTP.
- [x] Implementar like, unlike, comentario, update y delete.
- [ ] Comparar Node/Go en staging antes de mover tráfico; Node continúa siendo escritor principal.

## Fase 4L — like de posts

- [x] Migrar `POST /api/v1/posts/like/{id}` con Bearer/cookie JWT.
- [x] Persistir el like con `$addToSet` y evitar duplicados atómicamente.
- [x] Cubrir autorización, ID inválido, post ausente, duplicado y errores de dependencia.
- [x] Validar contra MongoDB temporal por HTTP: like 200, repetición 409 y lectura posterior con un único like.
- [ ] Comparar Node/Go en staging.
- [x] Implementar unlike y comentarios en las fases siguientes.

## Fase 4M — unlike de posts

- [x] Migrar `POST /api/v1/posts/unlike/{id}` con Bearer/cookie JWT.
- [x] Eliminar el like con `$pull` atómico y devolver los likes restantes.
- [x] Cubrir autorización, ID inválido, post ausente, voto ausente y errores de dependencia.
- [x] Validar contra MongoDB temporal por HTTP: unlike 200, repetición 404 y lectura posterior vacía.
- [ ] Comparar Node/Go en staging.
- [x] Implementar comentarios en la fase siguiente.

## Fase 4N — comentarios de posts

- [x] Migrar `POST /api/v1/posts/comment/{id}` con Bearer/cookie JWT.
- [x] Validar payload y derivar autoría/fecha desde el servidor.
- [x] Persistir comentarios con `$push` e inicializar arrays legacy nulos/ausentes.
- [x] Validar contra MongoDB temporal por HTTP: comentario 201 y lectura posterior persistida.
- [ ] Comparar Node/Go en staging.
- [x] Implementar update/delete de posts.

## Fase 4O — actualización de posts

- [x] Migrar `PUT /api/v1/posts/{id}` con ownership derivado del JWT.
- [x] Aplicar actualización parcial estricta y preservar campos omitidos.
- [x] Proteger `likes`/`comments` y actualizar timestamps atómicamente.
- [x] Validar contra MongoDB temporal: `200`, propietario ajeno `403` y lectura posterior.
- [ ] Comparar Node/Go en staging.
- [x] Implementar delete de posts.

## Fase 4P — eliminación de posts

- [x] Migrar `DELETE /api/v1/posts/{id}` con ownership derivado del JWT.
- [x] Borrar atómicamente por `_id` y `username`.
- [x] Cubrir autorización, ID inválido, post ausente y errores de dependencia.
- [x] Validar contra MongoDB temporal: propietario ajeno `403`, delete `200` y lectura posterior `404`.
- [ ] Comparar Node/Go en staging y preparar canary/rollback.

## Fase 4Q — ownership legacy y staging

- [x] Añadir auditoría dry-run de posts sin `username` con `cmd/audit-post-ownership`.
- [x] Verificar la auditoría contra MongoDB temporal con documentos owned y legacy.
- [x] Mantener prohibido el backfill inferido y el tráfico Go para ownership no resuelto.
- [ ] Ejecutar matriz Node/Go real con URLs, revisión, secretos y observabilidad de staging.
- [ ] Resolver explícitamente los posts legacy, con backup y rollback aprobados.
## Fase 4W — listado público de posts

Se añadió `GET /api/v1/posts/` con el envelope de Express, orden determinista y
arrays seguros para documentos legacy. La ruta exacta sigue compartida con la
creación de posts, distinguiendo GET y POST.

## Fase 4X — creación de negocios

Se añadió la creación protegida de negocios con autoría derivada del JWT. Se
aceptan los aliases que usa el validador Express y se persiste el modelo Mongo
canónico; la validación de geocoding y la comparación de staging quedan pendientes.

## Fase 4Y — update/delete de negocios

Se añadieron update parcial y delete administrativo de negocios. La integración
real confirmó `201` create, `200` update, `200` delete y `404` en la lectura
posterior al borrado.
## Fase 4AH — actualización de perfil por ID

- [x] Migrar `PUT /api/v1/users/profile/:id` con JWT/cookie.
- [x] Derivar el usuario autenticado del JWT; permitir actualizar otro perfil sólo a un administrador activo.
- [x] Reutilizar validación estricta de perfil y no aceptar campos privilegiados.
- [x] Cubrir propietario, usuario ajeno y administrador con tests Go.
- [x] Verificar contra MongoDB temporal por HTTP: propietario `200`, ajeno `403`, admin `200` e ID inválido `400`.
- [ ] Comparar headers/envelopes con Express en staging.

## Fase 4AI — administración de caché

- [x] Migrar `GET /api/v1/cache/health`, `stats`, `flush`, invalidación por patrón/tag y monitor.
- [x] Mantener Redis como dependencia explícita, índice de tags persistente y guard admin activo.
- [x] Probar permisos admin, Redis no disponible, estadísticas, flush, patrón, tag y monitor con fakes y Redis real.
- [ ] Comparar envelopes, errores y métricas del grupo cache contra Express en staging.

## Fase 4AJ — geocoding best-effort

- [x] Añadir cliente Google Geocoding con timeout, límite de respuesta y validación de estado.
- [x] Geocodificar `address` sólo cuando falta `location` en restaurantes, negocios, doctores, mercados y santuarios.
- [x] No sobrescribir coordenadas explícitas ni fallar el write si Google no está configurado o devuelve error.
- [x] Cubrir mapeo de coordenadas y comportamiento sin API key con tests.
- [ ] Verificar cuota, latencia y resultados reales con `GOOGLE_MAPS_API_KEY` en staging.
