# Caché de lectura Go

Go aplica read-through Redis sólo a lecturas públicas `GET` de restaurantes,
negocios, recetas y reviews. Las claves usan el prefijo `go:read:` para no
compartir entradas con Node durante la coexistencia.

La función está detrás de `READ_CACHE_ENABLED` y queda desactivada por defecto;
se habilita sólo después de validar el canary o cuando Go sea el escritor
autoritativo.

- TTL: restaurantes/negocios 5 minutos, recetas 10 minutos y reviews 3 minutos.
- La consulta se normaliza con el path y query ordenada.
- Se conservan los `ETag`/`Cache-Control` que genere el handler y una petición
  condicional puede responder `304` desde Redis cuando existe `ETag`.
- Las respuestas autenticadas no se almacenan.
- Después de un write exitoso se invalidan las claves del dominio y reviews de
  forma best-effort; un fallo de Redis no revierte el write PostgreSQL.
- `/api/v1/cache/stats` expone hit ratio y total de requests del proceso Redis.

La validación contra Express con Redis y PostgreSQL reales sigue siendo un gate de
staging.
