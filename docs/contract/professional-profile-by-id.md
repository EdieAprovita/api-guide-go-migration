# Contrato: perfil profesional público

`GET /api/v1/professionalProfile/{id}` es público y conserva el envelope de Express.

| Caso | Status | Cuerpo/headers |
| --- | ---: | --- |
| ObjectId válido y documento presente | 200 | `{success:true,message,data}` |
| `If-None-Match` coincide | 200 | se devuelve el cuerpo; Express no aplica 304 |
| ObjectId ausente o inválido | 404 | `{success:false,message}` |
| Documento inexistente | 404 | `{success:false,message}` |
| Dependencia Mongo no disponible | 500 | `{success:false,message}` |

El mensaje de éxito se conserva literalmente como `Profession fetched successfully`
por compatibilidad con Express. `data` conserva los campos anidados de contacto,
skills, experiencia, educación, redes sociales, reseñas, rating y timestamps.
