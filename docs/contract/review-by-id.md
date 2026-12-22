# Contrato: ficha pública de reseña

`GET /api/v1/reviews/{id}` es público y devuelve `{success:true,data}`.

La implementación Express tenía una discrepancia entre la ruta `/:id` y el
controlador (`reviewId`); se corrigió para que la lectura sea operativa.

| Caso | Status | Cuerpo/headers |
| --- | ---: | --- |
| ObjectId válido y documento presente | 200 | `{success:true,data}` |
| `If-None-Match` coincide | 200 | se devuelve el cuerpo; Express no aplica 304 |
| ObjectId inválido | 400 | `{success:false,message}` |
| Documento inexistente | 404 | `{success:false,message}` |
| Dependencia Mongo no disponible | 500 | `{success:false,message}` |

`data` conserva rating, título, contenido, visita, entidad polimórfica,
autor, tags, votos útiles y timestamps. La población de `author` desde Redis o
otra colección no se mezcla con este piloto read-only.
