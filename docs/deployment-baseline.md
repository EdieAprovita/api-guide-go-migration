# Línea base de despliegue para el port

## Evidencia observada

| Superficie | Valor actual | Riesgo para el port |
| --- | --- | --- |
| Docker/Cloud Run | `PORT=8080`, `EXPOSE 8080` | Es el candidato para el piloto Cloud Run. |
| Kubernetes | contenedor y Service en `5001` | No coincide con Docker/Cloud Run; no mover tráfico hasta confirmar el entrypoint real. |
| Probes Kubernetes | `/api/v1` | No equivale a `/health` ni `/health/ready`; puede ocultar una dependencia caída. |
| Compose/API local | normalmente `5001` | Útil para desarrollo, no es evidencia de producción. |
| CI | quality checks y tests con Redis; Mongo Memory Server | No demuestra el despliegue activo ni el router de producción. |
| Cloud Run | documentación apunta a `europe-west1` | Confirmar servicio, revisión, región, secretos y porcentaje de tráfico con el propietario. |

## Gate antes de Fase 2

- Confirmar con `gcloud run services describe` el servicio, región, revisión activa,
  puerto, probes, CPU/memoria, concurrencia, secretos y tráfico.
- Confirmar si el ingreso permite enrutar solo `/api/v1/restaurants/{id}`. Si solo
  reparte tráfico por revisión completa, mantener Go en staging.
- Elegir una única pareja de probes para cada entorno y probar liveness sin Mongo
  y readiness con Mongo caído/disponible.
- Registrar rollback al porcentaje anterior y ejecutar una lectura después de una
  escritura hecha por Node.

El preflight local ahora completa sus 26 comprobaciones: 24 pasan, 1 queda como
warning porque no se encuentra el servicio remoto y 1 no puede verificarse porque
el daemon Docker de OrbStack no está activo. Esto no se interpreta como fallo del
Dockerfile; requiere repetir el build con el daemon disponible.

## No mezclado intencionalmente

La actualización de MongoDB 6.0, la normalización de JWT/Redis y la corrección de
la caché quedan como tareas separadas. Mezclarlas con el cambio de runtime haría
imposible atribuir una regresión al port.
