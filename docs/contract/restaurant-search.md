# Búsqueda de restaurantes

`GET /api/v1/restaurants/search` es una ruta nueva y paginada; mantiene intactos `GET /api/v1/restaurants` y `/restaurants/top-rated`.

## Parámetros

- `q`: búsqueda parcial, insensible a mayúsculas, por nombre (1–100 caracteres).
- `cuisine`: coincidencia exacta, insensible a mayúsculas (1–50 caracteres).
- Se requiere `q`, `cuisine` o una pareja `latitude`/`longitude`.
- `latitude` y `longitude` deben enviarse juntas dentro de los rangos WGS84 `-90..90` y `-180..180`.
- `radius` se expresa en metros, admite 1–50000 y usa 5000 por defecto cuando hay coordenadas.
- `page`: entero 1–100000; predeterminado 1.
- `limit`: entero 1–100; predeterminado 10.

La búsqueda geográfica filtra documentos con ubicación GeoJSON válida dentro del radio. Los resultados conservan el orden por `createdAt` descendente y `_id` descendente como desempate. La respuesta contiene `data` y `pagination` (`currentPage`, `itemsPerPage`, `totalItems`, `totalPages`). Las seis colecciones geográficas tienen índice `2dsphere`.

## Ejemplo

```sh
curl 'http://localhost:8080/api/v1/restaurants/search?q=vegan&cuisine=Mexican&page=1&limit=10'
```
