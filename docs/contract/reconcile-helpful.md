# Reconciliación de helpful votes

Comando administrativo: `go run ./cmd/reconcile-reviews`.

- Dry-run por defecto; no modifica MongoDB.
- `-apply` habilita explícitamente las correcciones.
- `-uri`, `-database` y `-timeout` permiten configurar la ejecución; también
  existen `MONGODB_URI`, `MONGODB_DATABASE` y `RECONCILE_TIMEOUT`.
- La salida JSON reporta `scanned`, `divergent` y `updated`.

El comando normaliza `helpfulVotes` ausente o `null` a `[]` y establece
`helpfulCount` a la longitud del array. Es idempotente: una segunda ejecución
`-apply` no cambia documentos ya corregidos.

Gate: ejecutar primero dry-run, revisar la cantidad divergente y conservar un
backup/export de la colección antes de usar `-apply` en cualquier entorno real.
