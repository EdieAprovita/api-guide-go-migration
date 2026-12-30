# Plan: API PostgreSQL-native desde cero

## Objetivo

Entregar la API Go con PostgreSQL/PostGIS como única base, una instalación nueva vacía y los contratos públicos `/api/v1` preservados. No hay copia de datos previa ni seed de catálogo implícito. La decisión está registrada en [ADR-001](../docs/decisions/0001-postgresql-native-fresh-install.md).

## Fases y aceptación

### 1. Esquema y configuración

- [x] Migraciones versionadas para todos los dominios y extensión PostGIS.
- [x] `POSTGRES_URL` obligatorio y validado; retirar selección por flags de store.
- [x] ID interno hexadecimal de 24 caracteres con generación segura y JSON compatible.

### 2. Runtime PostgreSQL-only

- [x] Construir todos los repositorios sobre un pool `pgxpool` compartido.
- [x] Readiness y deep health informan PostgreSQL; Redis permanece opcional.
- [x] Retirar adaptadores, comandos y dependencias de la base anterior.
- [ ] Añadir y pasar smoke de una base vacía migrada, con arranque de API y lectura pública sin catálogo.

### 3. Verificación y documentación

- [x] Runners locales de schema, migraciones y repositorios usan bases descartables.
- [ ] Repetir suite completa, vet, build, race, OpenAPI y runners P0/P1/P3 tras la eliminación completa.
- [ ] Revisión independiente del diff final y sincronizar docs/CI con la arquitectura vigente.

### 4. Despliegue externo

- [ ] Definir PostgreSQL, rol, backup/restore, TLS, límites, probes y observabilidad del entorno destino.
- [ ] Ejecutar staging y validación operativa antes de cualquier despliegue productivo.

## Límites

La base fresca queda vacía. Una carga de contenido inicial requiere un seed PostgreSQL revisado por separado. No se cambia infraestructura externa ni se despliega desde los runners locales.
