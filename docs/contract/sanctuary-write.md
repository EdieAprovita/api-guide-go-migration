# Escrituras de santuarios

`POST /api/v1/sanctuaries` requiere JWT/cookie y usuario activo. `PUT` y
`DELETE` requieren admin. Se preservan los campos anidados de animales,
caretakers y contacto; la autoría se deriva del JWT.

Create, update y delete conservan estados y mensajes de Express. La ubicación
explícita se persiste; el geocoding externo continúa como comprobación de
staging cuando esté disponible.
