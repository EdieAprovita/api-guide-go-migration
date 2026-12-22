# Auditoría de ownership de posts legacy

`cmd/audit-post-ownership` es un comando de sólo lectura. No asigna propietarios ni modifica documentos.

Salida JSON:

```json
{
  "dryRun": true,
  "scanned": 100,
  "owned": 98,
  "missingOwner": 2,
  "sampleIDs": ["...", "..."]
}
```

Los posts en `missingOwner` no pueden actualizarse ni eliminarse con ownership seguro. La corrección debe venir de un mapping explícito respaldado por evidencia de negocio; nunca se debe inferir automáticamente ni habilitar tráfico Go antes del backfill aprobado.
