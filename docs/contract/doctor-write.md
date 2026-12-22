# Escrituras de doctores

`POST /api/v1/doctors` requiere JWT/cookie y usuario activo. `PUT` y `DELETE`
requieren admin. La autoría se deriva del JWT; no se aceptan campos desconocidos
ni autoría enviada por el cliente.

Create, update y delete conservan los estados y mensajes principales de Express.
La ubicación enviada explícitamente se persiste; el geocoding externo de Express
es best-effort y queda como gate de staging cuando exista una clave de Google.
