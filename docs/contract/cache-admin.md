# Contrato de administración de caché

Go expone la superficie administrativa de Express bajo `/api/v1/cache`.

| Método | Ruta | Auth | Resultado |
|---|---|---|---|
| `GET` | `/health` | pública | Estado Redis y estadísticas básicas |
| `GET` | `/stats` | admin | `stats`, `performance` y `timestamp` |
| `DELETE` | `/flush` | admin | Vacía la base Redis seleccionada |
| `DELETE` | `/invalidate/{pattern}` | admin | Borra claves con `SCAN` por lotes |
| `DELETE` | `/invalidate-tag/{tag}` | admin | Borra claves indexadas en `cache:tags:{tag}` |
| `POST` | `/monitor/{start|stop}` | admin | Inicia o detiene el muestreo periódico |

Los índices de tags se almacenan en Redis para no perderse al reiniciar la API. Las métricas de hits son cero mientras no exista una ruta Go que use una capa de cache de lecturas; no se mezclan con las operaciones de autenticación.
