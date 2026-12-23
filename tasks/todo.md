# Tareas locales de cierre

## Completadas

- [x] Probar el drenado HTTP con una solicitud en curso y `-race`.
- [x] Alinear `rating` y `numReviews` en ficha, lista y búsqueda con las reseñas actuales.
- [x] Añadir validación GeoJSON exacta, búsqueda por radio e índices `2dsphere` en las seis colecciones.
- [x] Probar moderación HTTP con Mongo local, guardados de recetas y restaurantes, índices y aislamiento.
- [x] Ejecutar `scripts/verify-local.sh` y las integraciones Mongo dirigidas con `-race`.

## Pendientes por dependencias

- [x] Medir latencia con dataset sintético compartido; resultados Go/Express en [benchmark-plan.md](../docs/benchmark-plan.md).
- [ ] Medición con perfil representativo de producción; no hay datos de tráfico autorizados para esta aplicación local.
- [x] Evaluar índices candidatos con `explain` sobre dataset sintético; solo se conservaron índices que mejoraron consultas medidas.
- [x] Recuperación SMTP local terminada y verificada contra un capturador SMTP de loopback; configuración remota rechazada.

## Cierre de medición local — 2026-12-22

- [x] Evaluar consultas e índices candidatos con `explain` en base temporal sintética. Resultados: [benchmark-plan.md](../docs/benchmark-plan.md).
- [x] Registrar rendimiento HTTP local con dataset sintético; no usar estas cifras como benchmark de tráfico real o de paridad Go/Node.
- [x] Confirmar que los índices declarados en los repositorios coinciden con los creados durante el ensayo.
- [x] Comparación local Go/Express sobre una misma base sintética y endpoint común; ver [benchmark-plan.md](../docs/benchmark-plan.md).
- [x] Recuperación SMTP local terminada y verificada contra un capturador SMTP de loopback; configuración remota rechazada.

## Actualización de cierre — 2026-12-22

- [x] Implementar recuperación con SMTP loopback, proteger contra enumeración, y probar reset/login con correo capturado local.
- [x] Generar colección Postman con 108 operaciones del OpenAPI y ejecutar la pasada de superficie local (108 sin respuestas 5xx).
- [x] Benchmark Go/Express local completado sobre datos sintéticos compartidos; ver [benchmark-plan.md](../docs/benchmark-plan.md).
