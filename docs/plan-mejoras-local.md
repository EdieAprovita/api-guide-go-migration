# Plan de mejoras para API Guide Go en local

> Archivo histórico del port original. Describe decisiones y comprobaciones anteriores; no define el runtime actual. La implementación vigente usa PostgreSQL/PostGIS desde una base vacía. Consulta [architecture](architecture.md), [deployment baseline](deployment-baseline.md) y [migration status](migration-status.md).


Base revisada: `0eedad8`. El objetivo es que la API se pueda instalar, verificar y evolucionar en local con datos repetibles. El plan conserva la compatibilidad de `/api/v1` y propone una ruta separada si una mejora cambia un contrato usado.

## Alcance

- **Acordado:** app local, revisión de producto, diseño del sistema, arquitectura y CI/CD. Google Maps, GCP, staging y despliegues quedan fuera del alcance actual.
- **Implementado:** CI de GitHub Actions para validar cambios junto con la ejecución local. **Fuera de alcance:** CD o distribución de artefactos.
- **Evidencia actual:** suites Go y Node, `go vet` y build de Go pasan. La prueba anterior con servicios temporales cubrió 46 casos de lectura y 22 comprobaciones del smoke Go. Las mejoras propuestas requieren pruebas nuevas con dependencias reales.

## Qué conviene mejorar

| Prioridad | Evidencia | Impacto y cambio propuesto |
| --- | --- | --- |
| P0 | Sesiones y caché comparten Redis. La administración de caché llama a una operación de limpieza de todo el espacio Redis seleccionado. [Composición](../cmd/api/main.go#L50) · [Store](../internal/auth/redis_store.go#L52) | Aislar la administración de caché. Las sesiones activas, revocaciones y claves ajenas deben sobrevivir a las operaciones de caché. |
| P0 | La renovación de sesión efectúa varias operaciones separadas. La revocación global usa una marca de usuario que también puede afectar un login nuevo. [Verificación](../internal/auth/token.go#L134) · [Renovación](../internal/auth/token.go#L196) · [Revocación](../internal/auth/token.go#L231) | Hacer atómica la transición de renovación en el store y definir revocación de sesiones anteriores con un estado o versión explícitos. |
| P0 | Recuperación genera y registra un token sin entregarlo. Validar el token y escribir la nueva contraseña son pasos separados. [Handler](../internal/httpapi/user_recovery_admin_handler.go#L25) · [Mongo](../internal/user/mongo_repository.go#L135) | Entregar el enlace mediante un buzón SMTP local, consumirlo una sola vez y definir qué sucede con las sesiones anteriores. Mantener la respuesta uniforme para cuentas existentes y ausentes. |
| P0 | La edición de perfiles profesionales comprueba el rol y escribe por ID sin incluir autoría en el filtro. [Handler](../internal/httpapi/professional_profile_write_handler.go#L92) · [Mongo](../internal/professionalprofile/mongo_repository.go#L103) | Aplicar una regla explícita de propietario y documentar por separado el permiso administrativo. Cubrir propietario, otro profesional y administrador. |
| P1 | El OpenAPI contiene 28 referencias a `components.responses.ErrorResponse` que no resuelven. Algunos estados de reviews están mal ubicados y `/health*` vive fuera del servidor base `/api/v1`. [Referencias](../internal/httpapi/openapi.yaml#L1400) · [Reviews](../internal/httpapi/openapi.yaml#L3390) · [Rutas](../internal/httpapi/handler.go#L191) | Validar semánticamente la especificación servida. Comparar cuerpos, errores, cabeceras relevantes y persistencia en la matriz, con diferencias intencionales anotadas. |
| P1 | El listado de restaurantes valida radio y paginación sin trasladarlos a Mongo. El ranking actual devuelve reseñas y tampoco aplica los filtros que recibe. [Listado](../internal/httpapi/restaurant_write_handler.go#L102) · [Ranking](../internal/httpapi/restaurant_top_rated_handler.go#L17) | Crear un flujo de descubrimiento verificable con filtro, página, distancia y orden estable. Conservar el ranking legado hasta resolver el contrato con sus consumidores. |
| P1 | La ficha persiste valoración y conteo, mientras las estadísticas agregan desde reseñas. El listado y las estadísticas usan filtros legacy distintos. [Ficha](../internal/restaurant/model.go#L29) · [Reseñas](../internal/review/mongo_repository.go#L263) | Definir reseñas como origen del resumen e igualar ficha, listado y estadísticas tras altas, cambios y bajas. Mantener lecturas de datos legacy con fixtures. |
| P1 | Arranque crea índices solo en tres colecciones y el cierre HTTP comienza en una goroutine sin espera explícita de drenado antes de limpiar los clientes. [Índices](../cmd/api/main.go#L70) · [Cierre](../cmd/api/main.go#L127) | Hacer reproducibles los índices de integridad y esperar solicitudes en vuelo. Añadir salud por dependencia según configuración y logs con duración real. |

## Diseño del sistema propuesto

`Consumidor → net/http → casos de uso → repositorios MongoDB`. Los casos de uso de identidad usan el store de sesiones y el puerto de correo local. Las lecturas públicas pueden usar una caché Redis independiente por namespace y configuración.

- **Aplicación:** conservar el monolito modular y el cliente Mongo compartido. Agrupar registro de rutas por dominio y simplificar los constructores a medida que cambien. Introducir casos de uso donde haya coordinación real, empezando por cuentas y reseñas. [Constructor actual](../internal/httpapi/handler.go#L90)
- **MongoDB:** definir unicidad de negocio e índices con una base vacía y una restaurada. Revisar el índice único de recetas antes de depender del error por duplicado. Para consultas geográficas, usar GeoJSON y `2dsphere` con coordenadas explícitas. Usar un criterio de desempate estable y medir consultas representativas con `explain`. [Creación de receta](../internal/recipe/mongo_repository.go#L79)
- **Redis:** separar los límites de las operaciones sobre caché y sesiones. Mantener las sesiones como dependencia del modo de autenticación avanzado y la caché de lectura desactivada por defecto hasta validar coherencia. Los datos de negocio deben persistir aunque falle la invalidación de caché. [Lectura cacheada](../internal/httpapi/read_cache.go#L33)
- **Operación local:** health de proceso, readiness por dependencia configurada y cierre con drenado antes de desconectar. Medir estado y duración por ruta, errores de dependencia y ratio de caché. Evitar identificadores individuales y datos privados en logs y métricas.

## Plan por fases

| Fase | Trabajo y dependencias | Criterio de cierre |
| --- | --- | --- |
| 1. Línea base reproducible | Crear un comando común para desarrollo y CI. Arranque y seed de MongoDB/Redis desechables, versión soportada de Go y Node, formato, vet, build y suites. Añadir la corrección y validación semántica de OpenAPI al mismo tramo de contrato. | El comando funciona en checkout limpio y en PR. Los servicios de prueba arrancan con datos sintéticos y se desmontan siempre. OpenAPI resuelve todas las referencias y modela correctamente salud, errores y cuerpos. |
| 2. Cuenta y aislamiento | Sobre el entorno anterior, acotar Redis, corregir renovación y revocación, cerrar la recuperación mediante SMTP local y comprobar permisos de perfil. Landear los cambios por tema con pruebas, manteniendo un editor por tramo. | Operaciones de caché conservan estado de sesiones, cada renovación válida se consume una sola vez, el login posterior a revocación funciona, el reset llega al buzón y se consume una vez, y la matriz de permisos se cumple. |
| 3. Datos, operación y contratos | Asegurar índices y compatibilidad de documentos, unificar el resumen de reseñas y ampliar la matriz de contrato a contenido y writes. Drenar el servidor y hacer observable el estado por dependencia. | Pruebas con Mongo/Redis prueban persistencia, duplicados, datos legacy, fallos controlados, lectura tras escritura y apagado con petición en vuelo. La matriz detecta una regresión de cuerpo aunque el status coincida. |
| 4. Descubrimiento | Usar índices y datos representativos de la fase 3. Entregar búsqueda por nombre/cocina, radio opcional y ranking de entidades con desempate. Documentar estados vacíos y ejemplos ejecutables. | Los filtros cambian resultados, los límites de radio se respetan y las páginas consecutivas carecen de duplicados en fixtures estables. Se registra una línea base de latencia y tiempo a primer resultado. |
| 5. Guardados y moderación | Construir sobre identidad de fase 2 y contratos de fase 3. Guardar restaurantes o recetas por usuario. Añadir reportes de reseñas, cola administrativa e historial de resolución antes de extender las interacciones sociales. | Dos peticiones equivalentes de guardado no duplican registros. Hay aislamiento por usuario, permisos de moderación y registro de cambios de estado. Un recorrido local cubre buscar, guardar, recuperar, reseñar y reportar. |

Los cambios de índices o datos se ensayan primero en copia local con diagnóstico de duplicados, verificación y restauración probada. Cada fase sale con tests y un diff revisado. Si un cambio de descubrimiento modifica la forma o el significado de una respuesta v1, la propuesta inicial es exponerlo en una operación aditiva.

### Impacto de los cambios transversales

| Área | Dependencias directas que se deben revisar juntas | Check que protege el cambio |
| --- | --- | --- |
| Sesiones y caché | Composición en `cmd/api`, store Redis, administración de caché y flujos refresh/logout/revoke. | Verificación real con Redis de expiración, revocación, permisos y aislamiento de claves. |
| Recuperación | Handler de usuarios, persistencia del reset, adaptador SMTP y sesiones previas. | Solicitud con respuesta uniforme, correo capturado localmente, consumo atómico y sesión posterior válida. |
| Descubrimiento y reseñas | Listados de catálogo, repositorios Mongo, resumen de ficha, caché y OpenAPI. | Contrato v1, paginación estable, consistencia tras modificar una reseña y lectura desde caché. |

## CI/CD y pruebas

- **Cada PR o push a la rama principal.** Ejecutar `gofmt` sobre archivos fuente, `go vet ./...`, `go build ./...`, `go test ./...`, pruebas con `-race` cuando el runner soporte CGO y `node --test scripts/*.test.mjs`. Fijar versiones compatibles y permisos mínimos. Validar el OpenAPI embebido.
- **Integración de PR.** Levantar MongoDB y Redis efímeros con health checks y un seed versionado. Usar el buzón SMTP en la fase 2. Si falta una dependencia obligatoria, el trabajo de integración falla con diagnóstico. El smoke crea una cuenta incluso sin habilitar el CRUD de posts. [Smoke](../scripts/local-smoke.mjs#L93)
- **Paridad de contrato.** Mantener la comparación Express↔Go como herramienta de migración. La matriz de referencia compara status y negocia ETag en escenarios condicionales. Añadir esquema, campos semánticos, cookies/cabeceras y operaciones autenticadas. Comparar por significado y registrar diferencias esperadas. [Comparador](../scripts/contract-compare.mjs#L12)
- **Medición.** Separar arranque en frío y cargas calientes. Consumir el cuerpo y contar respuestas inesperadas, además de fallos de transporte. Guardar percentiles y tamaño de muestra sobre el mismo escenario. [Benchmark](../scripts/http-benchmark.mjs#L37)
- **CD opcional.** Automatizar binario y checksum por tag cuando exista necesidad de distribución. El alcance acordado termina en validación local y CI.

La cobertura de paquetes de la revisión dirigida fue HTTP 69,2 %, auth 48,5 %, restaurantes 1,0 % y reseñas 5,2 %. Las primeras pruebas de Mongo deben abarcar reglas de unicidad, persistencia, transiciones concurrentes y compatibilidad de documentos. El porcentaje global deja esas prioridades ocultas.

## Experiencia de producto

| Flujo | Entrega mínima | Señal que se medirá con fixtures |
| --- | --- | --- |
| Encontrar un lugar adecuado | Buscar por nombre y cocina, ubicar por radio opcional y abrir una ficha. | Tiempo hasta el primer resultado útil, búsquedas vacías y consistencia al paginar. |
| Volver a una opción | Guardar y recuperar lugares y recetas propios desde cualquier sesión válida. | Éxito en recuperar guardados y ausencia de duplicados. |
| Confiar en reseñas | Mostrar el mismo resumen en ficha y en estadísticas. Reportar reseñas y ver el avance del caso cuando el contrato lo permita. | Discrepancias tras editar y tiempo hasta resolver un reporte. |
| Consumir la API | OpenAPI válido, errores y paginación coherentes, ejemplos ejecutables y puesta en marcha repetible. | Tiempo desde clonar hasta el primer recorrido de autenticación y catálogo. |

La revisión se apoyó en los pasos que un consumidor puede completar con la API. Los indicadores son medidas propuestas. Usabilidad visual y accesibilidad requieren el cliente real.

## Agentes y evidencia de la revisión

Los seis perfiles Codex están en [`.codex/agents/`](../.codex/agents). `api_orquestador` divide trabajo y consolida evidencia. `api_arquitectura` revisa diseño y datos. `api_producto` prioriza flujos. `api_implementador` edita. `api_revisor` revisa el diff. `api_qa` verifica contratos y CI. Todos heredan permisos de la sesión. [Documentación de agentes de Codex](https://developers.openai.com/codex/multi-agent#custom-agents)

Tres subagentes revisaron áreas independientes. GitHub MCP devolvió cero ejecuciones `push` para el commit base y el checkout carece de workflows. El índice GitNexus visible corresponde a otro proyecto. El impacto se trazó localmente siguiendo llamadas, registros de rutas, repositorios y fixtures.

El plan local de arquitectura, datos, contratos y funcionalidades se ejecutó; consulta el [estado consolidado](estado-plan-mejoras.md) para la evidencia y los límites vigentes. El workflow de CI de GitHub ejecuta pruebas en PR, push a `main` y activación manual. No realiza CD ni despliegue.
