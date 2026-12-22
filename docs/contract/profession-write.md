# Escrituras de profesiones

`POST /api/v1/professions` requiere JWT/cookie y usuario activo. `PUT` y `DELETE`
en `/:id` requieren además admin. La autoría se deriva del JWT y los campos
desconocidos se rechazan.

La creación devuelve `201` con `success`, `message` y `data`; update y delete
devuelven `200` con los mensajes de Express. La profesión debe tener nombre,
dirección y especialidad válidos. Los reviews de profesión siguen guardando
`entityType: Business` por compatibilidad con el controlador TypeScript.
