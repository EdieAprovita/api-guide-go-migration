> Inventario de referencia del port HTTP; el orden de migración descrito aquí ya concluyó. La API Go arranca sobre una base PostgreSQL vacía.

# Inventario histórico de dominios del port

Fuente: montajes reales de `src/app.ts`, routers de `src/routes` y
`swagger.yaml`. El contrato contiene 62 paths y 97 operaciones. Swagger marca
96 operaciones como protegidas por herencia de seguridad global, aunque el
código tiene varias lecturas públicas; cada operación debe declarar su propia
seguridad antes de generar clientes.

## Matriz de dominios

| Dominio | Lecturas | Escrituras | Política observada | Orden |
| --- | --- | --- | --- | ---: |
| Health | `/health`, `/health/ready`, `/health/deep` | ninguna | público; readiness depende de PostgreSQL | 0 |
| Restaurantes | lista, top-rated, ficha, reseñas | crear, actualizar, borrar, reseñas | lecturas públicas; escritura `protect`; update/delete `admin` | 1 |
| Negocios | lista/ficha | CRUD y reseñas | lectura pública; escritura `protect`; update/delete `admin` | 1 |
| Doctores | lista/ficha | CRUD y reseñas | lectura pública; escritura `protect`; update/delete `admin` | 1 |
| Mercados | lista/ficha/reseñas | CRUD | lectura pública; escritura `protect`; update/delete `admin` | 1 |
| Recetas | lista/ficha/reseñas | CRUD | lectura pública; escritura; update/delete `protect + admin` | 1 |
| Profesiones | lista/ficha/reseñas | CRUD | lectura pública; update/delete `protect + admin` | 1 |
| Santuarios | lista/ficha | CRUD y reseñas | lectura pública; escritura `protect`; update/delete `protect + admin` | 1 |
| Perfiles profesionales | lista/ficha | crear/actualizar/borrar | `protect + professional`; borrar además `admin` | 2 |
| Posts | lista/ficha | crear, like, comment, update, delete | lecturas públicas; todas las escrituras `protect` | 2 |
| Reviews | ficha/helpful | update, delete, helpful | `protect` según operación; ownership debe verificarse | 2 |
| Usuarios/auth | login/register/reset/refresh | logout, revoke, perfil, administración | sesiones, cookies, JWT y Redis | 3 |
| Cache/admin | health | flush, invalidate, monitor | admin-only salvo health | 4 |

## Invariantes de autenticación

- Mantener interoperabilidad de JWT, cookies, roles `user/professional/admin` y
  contraseñas existentes durante coexistencia.
- El código lee `JWT_EXPIRES_IN` y `JWT_REFRESH_EXPIRES_IN`, mientras Compose y
  README documentan `JWT_EXPIRE` y `JWT_REFRESH_EXPIRE`; normalizar antes de
  migrar auth.
- `TokenService` guarda refresh tokens en Redis con TTL fijo de 7 días; no
  cambiar ese TTL como parte del port sin una decisión explícita.
- Probar revocación individual, revocación global, blacklist, logout, expiración
  y caída de Redis con ambos runtimes.

## Orden y gates

1. Completar paridad de la ficha de restaurante en staging.
2. Migrar lecturas de catálogo una por una, sin escrituras Go.
3. Migrar lecturas de reseñas/posts cuando ownership y paginación estén cubiertos.
4. Migrar auth solo después de la matriz JWT/Redis verde.
5. Migrar escrituras con un único escritor por colección y rollback probado.
6. Mover endpoints de administración/cache al final.

No se considera seguro saltar directamente al paso 4 o 5: un rollback debe
permitir que Node lea documentos escritos por Go sin conversión de esquema.
