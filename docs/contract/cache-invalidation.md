# Contrato de invalidación de caché de reviews

## Alcance

La migración de `POST` y `DELETE /api/v1/reviews/:id/helpful` invalida las
entradas Redis que pueden contener la review, sus listas o sus estadísticas.
La invalidación es una operación posterior al write: si Redis no está
disponible, el voto se conserva y la respuesta HTTP no cambia a error.

## Claves invalidadas

Para una entidad `entityType`, `entityID` y una review `reviewID`, el servicio
aplica estos patrones, heredados del contrato de Express:

| Patrón | Propósito |
| --- | --- |
| `reviews:<entityType>:<entityID>:*` | Listas paginadas o filtradas de reviews |
| `reviews:stats:<entityType>:<entityID>` | Estadísticas agregadas |
| `review:<reviewID>` | Detalle de la review |
| `reviews-for-entity:<entityID>` | Índice/listado asociado a la entidad |
| `top-rated-reviews:<entityType>` | Caché de reviews destacadas del tipo |

La eliminación usa Redis `SCAN` por lotes de 100 claves y `DEL`; no usa
`KEYS`, para evitar bloquear Redis en producción.

## Garantías y límites

- El usuario se deriva del JWT y el write PostgreSQL se completa antes de invalidar.
- Un error de Redis se registra y no revierte el write PostgreSQL.
- La invalidación está conectada únicamente a helpful/unhelpful en esta fase.
- La creación, edición y borrado de reviews, y otros dominios de caché, quedan
  fuera de este slice.
- La paridad Node/Go con Redis real en staging sigue pendiente.

## Verificación

- `internal/review/cache_invalidator_test.go` comprueba los cinco patrones y
  el manejo de errores.
- `internal/auth/redis_store_test.go` comprueba contra Redis real que `SCAN`
  elimina sólo las claves coincidentes y conserva las demás cuando se ejecuta
  con `REDIS_TEST_ADDR`.
