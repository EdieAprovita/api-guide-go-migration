# `GET /api/v1/restaurants`

## Estado

Implementado en el piloto Go como lectura pública. La escritura de restaurantes
continúa separada en `POST /api/v1/restaurants`.

## Contrato cubierto

- `200` con `{ success: true, message, data }`.
- `400` cuando las coordenadas están incompletas o fuera de rango.
- `400` para `radius` fuera de `1..50000`, `page` menor que `1`, `limit` fuera de `1..100` o parámetros desconocidos.
- `404` si el repositorio no puede leer PostgreSQL, conservando el mapeo legado del controlador Express.
- La lista se ordena por `createdAt` descendente en el repositorio PostgreSQL.

La respuesta mantiene la forma observada en Express (`Restaurants fetched
successfully`). El filtrado geoespacial y la paginación efectiva no se aplican
todavía porque el controlador Express actual obtiene la colección completa; la
validación de sus parámetros sí se replica para evitar aceptar solicitudes que
Express rechaza.

## Verificación local

```sh
GOCACHE=/private/tmp/api-guide-go-gocache CGO_ENABLED=0 go test -count=1 ./internal/httpapi ./internal/restaurant
```

También se ejecutó una comprobación HTTP real contra PostgreSQL local: con un
documento sembrado temporalmente, el binario Go devolvió `200` y el documento
en `data`; una consulta con sólo `latitude` devolvió `400`. Esa comprobación no
es una comparación Node/Go de staging.

Queda pendiente comparar este endpoint contra Node desplegado con un fixture de
datos idéntico, incluyendo headers/cache y errores reales de PostgreSQL.
