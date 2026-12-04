# Delta OpenAPI pendiente

Antes de generar clientes, actualizar el contrato de Node/Go:

- añadir `operationId: getRestaurantById`;
- declarar el parámetro de ruta `id` como `required: true` y `type: string`;
- definir `security: []` para esta operación pública, aunque exista seguridad global;
- describir los envelopes 200/304/400/404/500 y `ETag`;
- mantener `/api/v1` como prefijo de servidor y `/health` fuera del prefijo.
