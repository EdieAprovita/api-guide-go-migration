# Contrato: creación de restaurantes

`POST /api/v1/restaurants` requiere un access token Bearer o cookie `jwt`.
El campo `author` siempre se toma del JWT; cualquier valor enviado por el
cliente no tiene autoridad.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Datos válidos | 201 | `{success:true,message,data}` con timestamps y autor JWT |
| Token ausente/inválido | 401 | `{success:false,message}` |
| Usuario inexistente | 404 | `{success:false,message}` |
| Usuario inactivo/eliminado | 401 | `{success:false,message}` |
| Payload desconocido o inválido | 400 | `{success:false,message}` |
| `restaurantName` duplicado | 409 | `{success:false,message}` |

Campos aceptados: `restaurantName` (2–100), `address` (máximo 200), `cuisine`
(al menos un valor), `contact`, `location` GeoJSON `Point`, `budget` (`$` a
`$$$$`) y `rating` (0–5). `address` no puede estar vacía. Go no ejecuta geocoding externo en este slice; si se
necesita geocoding, debe ocurrir antes de llamar a este endpoint o migrarse en
una fase separada.
