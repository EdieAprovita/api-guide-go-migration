# Delta OpenAPI

El delta histórico de Express quedó aplicado en `swagger.yaml`. Se conserva
esta nota para rastrear la decisión:

- añadir `operationId: getRestaurantById`;
- declarar el parámetro de ruta `id` como `required: true` y `type: string`;
- definir `security: []` para esta operación pública, aunque exista seguridad global;
- describir los envelopes 200/304/400/404/500 y `ETag`;
- mantener `/api/v1` como prefijo de servidor y `/health` fuera del prefijo.

La validación actual se ejecuta con el parser de contrato de la Fase 0; la
comparación contra Node y Go con dependencias reales en staging continúa
pendiente.
