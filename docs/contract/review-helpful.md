# Contrato: votos helpful en reviews

Ambas rutas requieren un access token Bearer o cookie `jwt`.

| Ruta | Caso | Status | Resultado |
| --- | --- | ---: | --- |
| `POST /api/v1/reviews/:id/helpful` | Voto válido | 200 | `{success:true,data:review}` |
| `POST /api/v1/reviews/:id/helpful` | ObjectId inválido | 400 | Error de validación |
| `POST /api/v1/reviews/:id/helpful` | Usuario inexistente/inactivo/eliminado | 401 | Error de autenticación |
| `POST /api/v1/reviews/:id/helpful` | Review inexistente | 404 | Error de recurso |
| `POST /api/v1/reviews/:id/helpful` | Usuario ya votó | 409 | Error de conflicto |
| `DELETE /api/v1/reviews/:id/helpful` | Voto válido | 200 | `{success:true,data:review}` |
| `DELETE /api/v1/reviews/:id/helpful` | Review o voto inexistente | 404 | Error de recurso |

El usuario se obtiene exclusivamente del JWT. PostgreSQL usa operaciones atómicas
`$addToSet`/`$pull` y ajusta `helpfulCount` en la misma operación. La invalidación
de cache de reviews queda pendiente porque Go aún no comparte el cache de Node.
El incremento/decremento supone que los documentos legacy ya mantienen
`helpfulCount == len(helpfulVotes)`; debe reconciliarse esa colección antes de
habilitar escrituras Go sobre datos inconsistentes.
