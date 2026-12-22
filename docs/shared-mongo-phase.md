# Fase: cliente Mongo compartido

## Estado

- [x] `cmd/api/main.go` crea un único cliente con `internal/mongodb.NewClient`.
- [x] Los diez repositorios reciben ese cliente mediante `NewMongoRepositoryWithClient`.
- [x] El proceso principal es el único propietario del `Disconnect` durante el shutdown.
- [x] Los constructores basados en URI se conservan temporalmente para compatibilidad.
- [x] Existe una prueba de regresión para la inyección de cliente y la colección de restaurantes.
- [x] Tests, `vet`, build y formato ejecutados correctamente.

## Contrato de ownership

`NewMongoRepositoryWithClient` no crea ni cierra conexiones. El caller debe
mantener vivo el cliente mientras existan los repositorios y llamar a
`Disconnect` una sola vez después de cerrar el servidor HTTP. Los constructores
URI-based siguen disponibles solo para compatibilidad interna y están marcados
`Deprecated`; no deben usarse desde `cmd/api` ni en código nuevo.

La composición productiva mantiene este orden: crear cliente, inyectarlo en los
diez repositorios, iniciar HTTP, cerrar HTTP y finalmente desconectar Mongo.
Readiness usa uno de esos repositorios y, por tanto, valida el mismo pool que
atiende las peticiones.

## Pendiente

- [ ] Validar la misma topología con MongoDB y tráfico reales en staging.
- [x] Validar localmente la topología completa con MongoDB aislado y tráfico HTTP real; la API temporal y sus fixtures fueron detenidos/eliminados.
- [ ] Eliminar los constructores URI-based cuando termine la coexistencia.
- [ ] No migrar escrituras, JWT, Redis o permisos dentro de esta fase.
