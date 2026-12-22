# Escrituras de mercados

`POST /api/v1/markets` requiere JWT/cookie y usuario activo. `PUT` y `DELETE`
requieren admin. La autoría siempre se deriva del JWT y se rechazan campos
desconocidos.

Create devuelve `201` con mensaje y data; update/delete devuelven `200` con los
mensajes de Express. Se validan nombre, dirección, imagen y tipo de mercado.
