# Checks de implementación

## Fase 0 — Referencia y contrato

- [x] OpenAPI corregido para la ficha pública (`operationId`, `id`, seguridad y respuestas).
- [x] Matriz reproducible de casos en `docs/contract/restaurant-by-id-cases.json`.
- [x] Parser YAML y assertions del contrato ejecutados correctamente.
- [ ] Comparación HTTP contra Node con MongoDB/Redis reales en staging.
- [x] Línea base de puertos, probes, CI/CD y Cloud Run documentada.
- [x] Plan de benchmark con umbrales y escenarios definido.
- [x] Comparador HTTP Node/Go preparado y probado con servidores locales simulados.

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

## Fases posteriores

- [ ] Paridad de carga y SLO.
- [ ] Lecturas de catálogo y reseñas.
- [ ] JWT, cookies, Redis y permisos.
- [ ] Escrituras con un único escritor.
- [ ] Retiro de Node tras observación.
