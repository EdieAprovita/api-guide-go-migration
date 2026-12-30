# Smoke local de la API Go

El runner usa un usuario generado por ejecución y no imprime tokens ni
contraseñas. Los writes están desactivados por defecto. Al habilitarlos, crea
y elimina un post propio. Si se proporciona un restaurante existente, prueba
también su guardado y el ciclo de vida de una reseña propia, que elimina al
completar el flujo.

## Requisitos

PostgreSQL debe estar disponible y la API debe apuntar a una base de prueba aislada. Redis y `JWT_REFRESH_SECRET` se requieren para auth
avanzada. `SMOKE_RECIPE_ID` habilita pruebas con una receta existente.

## Ejecución

```sh
node scripts/local-smoke.mjs http://127.0.0.1:8082
```

Variables opcionales:

- `SMOKE_ENABLE_WRITES=true`: create → read → update → delete de un post propio. Con `SMOKE_RESTAURANT_ID`, prueba además guardar y quitar el restaurante, y create → read → update → delete de una reseña temporal propia.
- `SMOKE_ADVANCED=true`: refresh, logout, relogin y revoke-all.
- `SMOKE_REQUIRE_CACHE=true`: exige que `/api/v1/cache/health` responda `200`.
- `SMOKE_RESTAURANT_ID=<id>`: valida `ETag` y `304` de una ficha existente. Combinado con writes habilita los flujos de reseña y guardado.
- `SMOKE_RECIPE_ID=<id>`: combinado con writes prueba guardar, listar y quitar una receta existente.
- `SMOKE_RUN_ID=<id>`: identifica la ejecución y hace único el usuario.
- `SMOKE_USERNAME`, `SMOKE_EMAIL`, `SMOKE_PASSWORD`: credenciales controladas.

Ejemplo completo:

```sh
SMOKE_ENABLE_WRITES=true \
SMOKE_ADVANCED=true \
SMOKE_RESTAURANT_ID="$RESTAURANT_ID" \
SMOKE_RECIPE_ID="$RECIPE_ID" \
SMOKE_RUN_ID=local-001 \
node scripts/local-smoke.mjs http://127.0.0.1:8082 \
  > local-smoke.json
```

El resultado distingue `PASS`, `FAIL` y checks omitidos (`skipped`). Forgot/reset
de contraseña y geocoding real no se ejecutan sin un proveedor autorizado y
`GOOGLE_MAPS_API_KEY`.
