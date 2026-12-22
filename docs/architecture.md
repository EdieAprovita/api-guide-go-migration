# Arquitectura de la base

La base mantiene la fuente de verdad en MongoDB y deja Redis fuera del primer
piloto para evitar trasladar las dos claves de caché inconsistentes de Node.
`net/http` recibe la petición, valida el ObjectId, el repositorio consulta la
colección `restaurants` y el handler serializa el envelope público.

## Cliente Mongo y ownership

`cmd/api` crea un único `*mongo.Client` mediante `internal/mongodb.NewClient` y
lo inyecta en los diez repositorios. Los repositorios sólo crean handles de
colección; no crean ni cierran pools. Durante shutdown se cierra primero HTTP y
después se ejecuta un único `Disconnect` del cliente compartido. Readiness hace
`Ping` usando ese mismo cliente.

Los constructores basados en URI permanecen únicamente como compatibilidad
legacy y están marcados `Deprecated`; código nuevo debe usar
`NewMongoRepositoryWithClient`.

## Límites

- `cmd/api`: composición, señales y ciclo de vida.
- `internal/config`: entorno validado.
- `internal/httpapi`: rutas, status, headers y envelope HTTP.
- `internal/restaurant`: contrato de dominio y adaptador Mongo.

## Texto alternativo del diagrama

Cliente → HTTP handler → Repository → MongoDB. Health consulta el proceso;
readiness consulta la disponibilidad de MongoDB. El handler no escribe datos y
el adaptador conserva ObjectId, fechas, ubicación y campos opcionales.

Los dos diagramas son grafos dirigidos pequeños (cliente → servicio → dependencia),
por lo que usan un layout Mermaid estable izquierda-a-derecha; no se usa force
layout ni se reducen etiquetas para caber en una vista densa.
