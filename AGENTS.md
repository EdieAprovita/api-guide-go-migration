# API Guide Go Migration

- La API usa Go con `net/http`, PostgreSQL/PostGIS y Redis opcional. Empieza en `cmd/api`, las rutas en `internal/httpapi` y el paquete de dominio afectado.
- Conserva los consumidores de `/api/v1`. Si cambia un contrato, sincroniza el OpenAPI embebido y sus fixtures relevantes.
- Usa datos sintéticos y servicios locales descartables para pruebas que escriben. Ejecuta `go test ./...`, `go vet ./...` y, si cambian los runners, `node --test scripts/*.test.mjs`.
- Usa los perfiles de `.codex/agents/` por encargo explícito. El principal coordina o delega a `api_orquestador`. `api_arquitectura`, `api_producto`, `api_revisor` y `api_qa` pueden revisar en paralelo. Mantén un solo editor, el principal o `api_implementador`.
- Los perfiles heredan los permisos de la sesión. Evita secrets y despliegues externos. Publicar cambios en GitHub requiere autorización en la tarea actual.
