# `GET /api/v1/doctors/`

Implementado como lectura pública. Devuelve `{ success, message, data }` con el
mensaje `Doctors fetched successfully`, sin filtros ni paginación, igual que
`DoctorService.getAll()` en Express. Los fallos de servicio conservan el `404`
legado del controlador Node. Se aceptan `/api/v1/doctors` y `/api/v1/doctors/`.
