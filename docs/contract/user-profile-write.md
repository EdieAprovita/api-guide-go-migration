# Contrato: actualización de perfil

`PUT /api/v1/users/profile` requiere un access token Bearer o cookie `jwt`.
El usuario sólo puede modificar su propio perfil.

| Caso | Status | Resultado |
| --- | ---: | --- |
| `username`, `firstName` o `lastName` válidos | 200 | Usuario actualizado sin password |
| Token ausente o inválido | 401 | `{success:false,message}` |
| Campo desconocido, nombre menor de 2 o mayor de 50 | 400 | `{success:false,message}` |
| Usuario inexistente | 404 | `{success:false,message}` |
| Username duplicado | 400 | `{success:false,message}` |
| Cuenta inactiva/eliminada | 401 | `{success:false,message}` |
| Campo con valor `null` | 400 | `{success:false,message}` |
| Cuerpo `null` o más de un valor JSON | 400 | `{success:false,message}` |

Los campos se recortan antes de persistir. La actualización usa `$set` y conserva
los campos no enviados; no modifica roles, estados ni contraseña.
