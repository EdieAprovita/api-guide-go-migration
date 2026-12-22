# Fase 4L — like de posts

## Entregado

- `POST /api/v1/posts/like/{id}` protegido con Bearer/cookie JWT.
- Validación de ObjectId, autenticación y estado activo/no eliminado del usuario.
- Operación Mongo atómica con `$addToSet` para impedir duplicados bajo concurrencia.
- Respuestas deterministas `200`, `400`, `401`, `404`, `409` y `500`.
- Tests focalizados de JWT, cookie, usuario inactivo, método, ID inválido, post ausente, duplicado y dependencia.

## Verificación

- `go test -count=1 ./...`
- `go vet ./...`
- `go build -buildvcs=false ./...`
- `gofmt` y `git diff --check`
- Verificado con MongoDB temporal: creación 201, like 200, segundo like 409 y lectura posterior 200 con un único like persistido.

## Siguiente fase

Implementar `POST /api/v1/posts/unlike/{id}` con la misma autorización y una eliminación atómica; después migrar comentarios.
