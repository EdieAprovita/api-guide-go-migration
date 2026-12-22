# Contrato: creación de review de restaurante

`POST /api/v1/restaurants/{restaurantId}/reviews` requiere un access token Bearer o cookie `jwt`.
El autor se deriva del JWT; `author`, `entity`, `entityType` y `restaurant` enviados por el cliente no tienen autoridad.

| Caso | Status | Resultado |
| --- | ---: | --- |
| Review válida | 201 | `{success:true,data}` con autor, restaurante, timestamps y campos canónicos |
| Token ausente/inválido | 401 | La escritura no ocurre |
| Usuario inexistente | 404 | La escritura no ocurre |
| Usuario inactivo/eliminado | 401 | La escritura no ocurre |
| Restaurant ID inválido | 400 | La escritura no ocurre |
| Restaurante inexistente | 404 | La escritura no ocurre |
| Body desconocido o inválido | 400 | La escritura no ocurre |
| Mismo autor y restaurante | 409 | La unicidad se garantiza con el índice Mongo |
| Error de Mongo | 500 | No se expone el detalle interno |

El body acepta `rating` entero `1..5`, `title` de `5..100` caracteres, `content` de `10..1000`, `visitDate` no futura, `recommendedDishes` con elementos de hasta 50 y `tags` con elementos de hasta 30. Los valores de texto se recortan antes de persistir.

El write persiste `entityType: "Restaurant"`, `entity: restaurantId` y el alias legacy `restaurant: restaurantId`, además del `author` del JWT. Tras una creación válida se intenta invalidar la caché de reviews; un fallo de Redis no revierte el write Mongo ni cambia el 201.

Node continúa como escritor principal hasta validar este contrato en staging, read-after-write, backup, rollback y observabilidad.
