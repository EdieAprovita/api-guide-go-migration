# Smoke local de la API Go

El runner usa un usuario generado por ejecución y no imprime tokens ni
contraseñas. Los writes están desactivados por defecto; cuando se habilitan,
crea y elimina únicamente un post propiedad del usuario de smoke.

## Requisitos

MongoDB y Redis deben estar activos, y la API debe usar `JWT_SECRET`,
`JWT_REFRESH_SECRET` y `REDIS_ADDR` si se quiere probar auth avanzada.

## Ejecución

```sh
node scripts/local-smoke.mjs http://127.0.0.1:8082
```

Variables opcionales:

- `SMOKE_ENABLE_WRITES=true`: create → read → update → delete de un post propio.
- `SMOKE_ADVANCED=true`: refresh, logout, relogin y revoke-all.
- `SMOKE_REQUIRE_CACHE=true`: exige que `/api/v1/cache/health` responda `200`.
- `SMOKE_RESTAURANT_ID=<id>`: valida `ETag` y `304` de una ficha existente.
- `SMOKE_RUN_ID=<id>`: identifica la ejecución y hace único el usuario.
- `SMOKE_USERNAME`, `SMOKE_EMAIL`, `SMOKE_PASSWORD`: credenciales controladas.

Ejemplo completo:

```sh
SMOKE_ENABLE_WRITES=true \
SMOKE_ADVANCED=true \
SMOKE_RUN_ID=local-001 \
node scripts/local-smoke.mjs http://127.0.0.1:8082 \
  > local-smoke.json
```

El resultado distingue `PASS`, `FAIL` y checks omitidos (`skipped`). Forgot/reset
de contraseña y geocoding real no se ejecutan sin un proveedor autorizado y
`GOOGLE_MAPS_API_KEY`.
