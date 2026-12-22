# Contrato: deep health

`GET /health/deep` comprueba la disponibilidad de MongoDB y expone métricas
operativas mínimas del proceso.

| Estado | Status | Cuerpo |
| --- | ---: | --- |
| MongoDB disponible | 200 | `status: "healthy"`, `services.mongodb: true`, `timestamp`, `uptime` y `memory` |
| MongoDB no disponible | 503 | `status: "degraded"`, `services.mongodb: false`, `timestamp`, `uptime` y `memory` |

`uptime` se expresa como minutos enteros. `memory.rss`, `memory.heapUsed` y
`memory.heapTotal` se expresan como cadenas con sufijo `MB`; en Go, `rss` usa
la métrica portable `runtime.MemStats.Sys` como aproximación de memoria del
proceso. La respuesta no incluye datos de usuario ni credenciales.
