# Contrato: deep health

`GET /health/deep` comprueba PostgreSQL y expone métricas mínimas del proceso. Redis aparece en `services` cuando está configurado. No devuelve credenciales ni información de usuarios.

| Estado | Status | Cuerpo |
| --- | ---: | --- |
| PostgreSQL disponible | 200 | `status: "healthy"`, `services.postgres: true`, `timestamp`, `uptime` y `memory` |
| PostgreSQL no disponible | 503 | `status: "degraded"`, `services.postgres: false`, `timestamp`, `uptime` y `memory` |
| Redis configurado y disponible | sin cambio | `services.redis: true` |
| Redis configurado y no disponible | 503 | `status: "degraded"`, `services.redis: false` |

`uptime` se expresa como minutos enteros. `memory.rss`, `memory.heapUsed` y `memory.heapTotal` son cadenas con sufijo `MB`; `rss` usa `runtime.MemStats.Sys` como aproximación portable.
