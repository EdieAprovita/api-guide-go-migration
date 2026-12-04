# Fases de implementación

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
- Medir p95/p99, 5xx, CPU, memoria, conexiones, latencia Mongo, arranque en frío y costo.
- Verificar caché fría/caliente, actualización/borrado desde Node y vuelta a Node.
- Avanzar solo con paridad, cero 5xx nuevos y límites del plan.

## Fase 3 — Lecturas por dominios

- Mover catálogo y reseñas por grupos de rutas, una superficie a la vez.
- Mantener Mongo como fuente de verdad y un solo escritor durante coexistencia.

## Fase 4 — Escrituras y autenticación

- Normalizar expiraciones JWT/Redis y probar cookies, renovación, revocación, roles y contraseñas existentes.
- Migrar escrituras después de congelar invariantes y permisos.

## Fase 5 — Mejoras separadas

- Búsqueda geoespacial con radio acotado, orden determinista y paginación por cursor.
- Revisar índices, documentos legacy de reseñas y política de upgrade de MongoDB sin mezclarlo con el port.
