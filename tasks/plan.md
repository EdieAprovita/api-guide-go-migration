# Plan de cierre de migración incremental

> Este archivo conserva la secuencia y los gates registrados por fase. Los checks abiertos aquí no representan por sí solos trabajo local pendiente: consulta [estado-plan-mejoras.md](../docs/estado-plan-mejoras.md) para el cierre local vigente. Los checks de staging/producción siguen abiertos deliberadamente mientras ese entorno no forme parte del alcance.

## Fase 4AK — hardening y contrato servido

- [x] Aplicar headers de seguridad, CORS allowlist, correlation ID y límite global de cuerpo.
- [x] Añadir rate limiting local configurable con cota de memoria y excluir probes.
- [x] Configurar HTTPS y cookies `Secure` sin confiar en `X-Forwarded-*` por defecto.
- [x] Servir el contrato OpenAPI embebido en `/api-docs/openapi.yaml`.
- [x] Cubrir configuración, cookies, CORS, HTTPS, `429`, tamaño de cuerpo y docs con tests.
- [ ] Validar la política contra el proxy, réplicas y observabilidad de staging.

## Actualización — fase 4AG: recuperación y administración de usuarios
- [x] Añadir `forgot-password` con token aleatorio hasheado y respuesta no enumerable.
- [x] Añadir `reset-password` con expiración, un solo uso y bcrypt.
- [x] Añadir logout legacy `/api/v1/users/logout` y administración de usuarios protegida por admin.
- [x] Cubrir recuperación, reset, listado admin y delete con tests Go.
- [ ] Ejecutar flujo HTTP real de recuperación usando un proveedor de correo y comparar staging.

## Actualización — fase 4AF: CRUD de perfiles profesionales
- [x] Añadir create/update/delete para `/api/v1/professionalProfile`.
- [x] Aplicar guardas `professional` y `professional+admin` para delete.
- [x] Derivar `user` del JWT y persistir arrays anidados y timestamps.
- [x] Cubrir create, update, delete y rechazo de rol no profesional con tests Go.
- [ ] Ejecutar integración HTTP real con perfil profesional en Mongo y comparar staging.

## Actualización — fase 4AE: CRUD de santuarios
- [x] Añadir create/update/delete con JWT, usuario activo y admin para update/delete.
- [x] Persistir animales, caretakers, contacto, ubicación y timestamps en Mongo.
- [x] Cubrir create, update, delete, payload inválido y no-admin con tests Go.
- [ ] Verificar geocoding best-effort y secuencia HTTP contra Mongo en staging.

## Actualización — fase 4AD: CRUD de doctores
- [x] Añadir create/update/delete con JWT, usuario activo y admin para update/delete.
- [x] Derivar `author` del JWT y persistir contacto, ubicación y timestamps.
- [x] Cubrir create, update, delete, payload inválido y no-admin con tests Go.
- [ ] Verificar geocoding best-effort y la secuencia HTTP contra Mongo en staging.

## Actualización — fase 4AC: CRUD de mercados
- [x] Añadir create/update/delete de mercados con JWT, usuario activo y admin para update/delete.
- [x] Derivar `author` del JWT y validar nombre, dirección, imagen y tipo.
- [x] Persistir operaciones Mongo con timestamps, arrays y errores de entidad ausente.
- [x] Cubrir create, update, delete, payload inválido y no-admin con tests Go.
- [ ] Ejecutar secuencia HTTP real contra Mongo y comparación Node/Go en staging.

## Actualización — fase 4AB: CRUD de profesiones
- [x] Añadir create/update/delete de profesiones con JWT, usuario activo y admin para mutaciones destructivas.
- [x] Derivar `author` del JWT y rechazar `author`/campos desconocidos del body.
- [x] Persistir operaciones en Mongo con timestamps, arrays y errores de entidad ausente.
- [x] Cubrir create, update, delete, no-admin e ID inválido con tests Go.
- [ ] Ejecutar secuencia HTTP real contra Mongo y comparación Node/Go en staging.

## Actualización — fase 4AA: CRUD de recetas
- [x] Añadir `POST /api/v1/recipes` con JWT, usuario activo y autoría canónica.
- [x] Añadir `PUT /api/v1/recipes/:id` y `DELETE /api/v1/recipes/:id` con admin.
- [x] Persistir create/update/delete en Mongo y mapear duplicados de `title`.
- [x] Mantener `204` sin body en delete y envelopes de Express en create/update.
- [x] Cubrir creación, protección de `author`, update parcial, delete, payload inválido y errores de repositorio.
- [ ] Ejecutar create → GET → update → GET → delete → GET 404 contra Mongo real y comparar con Node en staging.

## Actualización — fase 4Z: creación de reviews de catálogo
- [x] Añadir creación autenticada para doctores, mercados, recetas, profesiones y santuarios.
- [x] Mantener aliases legacy `/add-review/:id` y rutas `/:id/reviews`.
- [x] Derivar `author` del JWT, comprobar usuario activo y entidad existente.
- [x] Reutilizar validación estricta de reviews, unicidad y invalidación best-effort de caché.
- [x] Cubrir las cinco entidades, rutas estándar/legacy, ID inválido y entidad ausente con tests Go.
- [ ] Ejecutar integración HTTP con MongoDB/Redis reales y comparar cada respuesta contra Node en staging.

## Actualización — fase 4R: listado público de restaurantes

- [x] Añadir `GET /api/v1/restaurants` sin cambiar la interfaz piloto de lectura por ID.
- [x] Implementar `restaurant.Lister` y lectura Mongo ordenada por `createdAt` descendente.
- [x] Replicar validación de `latitude`/`longitude`, `radius`, `page` y `limit`.
- [x] Cubrir respuesta 200, error de dependencia y queries inválidas.
- [ ] Capturar fixture Node/Go real para confirmar headers, caché y semántica de paginación.
- [x] Implementar `GET /api/v1/restaurants/top-rated` después de fijar la agregación de reviews de Express.

## Actualización — fase 4S: restaurantes top-rated

- [x] Añadir `GET /api/v1/restaurants/top-rated` como lectura pública.
- [x] Replicar filtro `Restaurant`, `rating >= 4`, orden y límite 10 de Express.
- [x] Validar la query de búsqueda sin inventar efectos que Express no aplica.
- [x] Cubrir fixtures 200/400/404 y respuesta con reviews.
- [x] Verificar filtro y orden contra MongoDB local real.
- [ ] Resolver en staging la diferencia `author` ObjectId vs `populate('author', 'name')`.

## Actualización — fase 4T: listado público de mercados

- [x] Añadir `GET /api/v1/markets/` y la variante sin slash.
- [x] Implementar lectura Mongo ordenada y envelope compatible con Express.
- [x] Cubrir fixtures de ambas formas de ruta y documentos vacíos.
- [ ] Comparar serialización y headers Node/Go en staging.

## Actualización — fase 4U: listado público de doctores

- [x] Añadir `GET /api/v1/doctors/` y variante sin slash.
- [x] Implementar lectura Mongo ordenada por `createdAt` y envelope Express.
- [x] Cubrir respuesta con documentos de la colección.
- [ ] Comparar serialización, headers y errores Node/Go en staging.

## Actualización — fase 4V: listados restantes de catálogo

- [x] Implementar negocios, recetas, profesiones, santuarios y perfiles profesionales.
- [x] Preservar envelopes especiales de recipes y professionalProfile.
- [x] Añadir lectura Mongo compartida, rutas con/sin slash y pruebas de contrato.
- [ ] Ejecutar integración Mongo real para las cinco colecciones.
- [ ] Comparar documentos legacy y headers contra Node en staging.

## Actualización — fase 4W: listado público de posts

- [x] Añadir `GET /api/v1/posts/` y la variante sin slash sin romper `POST`.
- [x] Implementar lectura Mongo ordenada y normalización de arrays legacy.
- [x] Cubrir envelope, método y lectura de colección.
- [ ] Verificar integración HTTP real y comparación Node/Go en staging.

## Actualización — fase 4X: creación de negocios

- [x] Añadir `POST /api/v1/businesses` protegido por JWT.
- [x] Derivar `author` del token y aceptar aliases `name/category` del validador Express.
- [x] Persistir la forma Mongo `namePlace/typeBusiness`, defaults y timestamps.
- [x] Cubrir autorización, validación y respuesta 201 con tests unitarios.
- [ ] Validar creación contra Mongo real y comparar geocoding/paridad en staging.

## Actualización — fase 4Y: update/delete de negocios

- [x] Implementar `PUT /api/v1/businesses/:id` con patch parcial y admin.
- [x] Implementar `DELETE /api/v1/businesses/:id` con admin y 404 determinista.
- [x] Probar autorización, update, delete y lectura posterior con Mongo real.
- [x] Implementar reviews de negocios y aliases legacy.

## Tareas verificables localmente

- [x] Contratos y handlers públicos existentes migrados.
- [x] Tests Go, vet, build y formato.
- [x] Comparador HTTP local y runner p50/p95/p99.
- [x] Runbook de preflight, canary y rollback.
- [x] Verificaciones HTTP reales pendientes de mercados y santuarios cerradas.
- [x] Manifiestos Docker/Kubernetes de Express parseados sin error.

## Tareas dependientes de staging

- [ ] Confirmar servicio, región, revisión, probes, secretos y tráfico activos.
- [ ] Ejecutar matriz Node/Go con MongoDB y Redis reales.
- [ ] Ejecutar benchmark equivalente y comparar p50/p95/p99, CPU, memoria y costo.
- [ ] Probar canary 1% y lectura posterior a escrituras de Node.
- [ ] Verificar rollback y periodo de observación.

## Actualización — fase cliente Mongo y contratos

- [x] Cliente Mongo único compartido por los diez repositorios.
- [x] Shutdown con un único `Disconnect` después de cerrar HTTP.
- [x] Constructores legacy marcados `Deprecated` y sin uso productivo.
- [x] Contratos de estadísticas y delta OpenAPI documentados con errores y envelopes.
- [x] Integración aislada final: Mongo real, `/health`, `/health/ready`, ficha pública 200/304/400/404 y reviews 200.

## Siguiente gate — paridad Node/Go en staging

- [ ] Recibir `NODE_BASE_URL` y `GO_BASE_URL` reales, región/revisión y acceso a observabilidad.
- [ ] Ejecutar la matriz de contratos con MongoDB/Redis reales.
- [ ] Ejecutar benchmark equivalente y comparar p50/p95/p99, 5xx, CPU, memoria y conexiones.
- [ ] Probar canary 1%, read-after-write desde Node y rollback.
- [ ] Mantener Node como escritor único hasta completar todos los checks.

## Slice funcional siguiente — deep health

- [x] Implementar `/health/deep` sin depender de staging, Redis ni auth.
- [x] Cubrir Mongo saludable y degradado con pruebas unitarias.
- [x] Ejecutar integración aislada: `/health/deep` 200 con Mongo y 503 tras detenerlo.
- [x] Comenzar e implementar auth básica: usuarios, registro, login, JWT access-only y perfil.
- [x] Completar auth avanzada: refresh rotativo, Redis, blacklist, logout y revocación global.
- [x] Probar auth avanzada con tests unitarios, suite Go e integración HTTP real MongoDB/Redis.
- [x] Migrar `PUT /api/v1/users/profile` con actualización parcial y ownership JWT.
- [x] Verificar el write de perfil con MongoDB real y payload inválido.
- [x] Migrar `POST /api/v1/restaurants` con auth, validación, defaults e índice único.
- [x] Verificar creación `201`, duplicado `409` y payload inválido `400` con Mongo real.
- [x] Migrar votos helpful/unhelpful de reviews con `$addToSet`/`$pull` atómicos.
- [x] Probar autorización, duplicate vote, missing vote e IDs inválidos.
- [x] Invalidar las claves Redis de reviews con `SCAN` después de helpful/unhelpful.
- [x] Verificar que un fallo de Redis no falla el write Mongo ni la respuesta HTTP.
- [x] Añadir reconciliación idempotente de `helpfulCount` con dry-run por defecto.
- [x] Verificar dry-run/apply/idempotencia en MongoDB temporal.
- [ ] Ejecutar paridad Node/Go de auth en staging cuando se reanude ese gate.
- [ ] Ejecutar paridad Node/Go de caché y votos en staging cuando se reanude ese gate.
- [ ] Mantener Node como escritor único hasta validar el write de perfil en staging.
- [x] Ejecutar integración Mongo real de registro/login/perfil: 201/200/200 y 401 para credenciales inválidas.

## Gate de cierre

No retirar Node ni migrar escrituras hasta que todas las tareas de staging estén
verdes, no existan 5xx nuevos y el rollback haya sido probado.
- [x] Cerrar la ruta pendiente `PUT /api/v1/users/profile/:id` con ownership/admin y validación compartida.
- [x] Migrar health, stats, flush, invalidación por patrón/tag y monitor con Redis real y guard admin.
- [x] Persistir la relación tag→clave en Redis en vez de mantenerla sólo en memoria.
- [x] Añadir read-through Redis público con TTL, ETag/304, métricas hit/miss e invalidación best-effort.
- [ ] Comparar la superficie cache completa contra Express en staging.
- [x] Añadir geocoding best-effort desde `address` para restaurantes, negocios, doctores, mercados y santuarios.
- [x] Corregir los estados `401`/`403` de administración de usuarios y caché.
- [ ] Validar geocoding real y cuota Google en staging.
- [x] Verificar la ruta por HTTP real con Mongo temporal para propietario, ajeno, admin e ID inválido.
- [x] Alinear autorización administrativa con Express aceptando `role=admin` y conservar `isAdmin` legado.
