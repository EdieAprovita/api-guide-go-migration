# Escrituras de perfiles profesionales

`POST`, `PUT` y `DELETE` operan sobre `/api/v1/professionalProfile`. Crear y
actualizar requieren JWT/cookie con `role: professional`; borrar requiere además
`isAdmin`. `user` se deriva del JWT en create y no se acepta del cliente.

Se conservan los arrays anidados `contact`, `skills`, `experience`, `education`
y `social`, además de los mensajes de Express. Los campos desconocidos se
rechazan para evitar escritura accidental de campos internos.
