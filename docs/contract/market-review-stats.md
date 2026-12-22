# Contrato: estadísticas públicas de reviews de mercado

`GET /api/v1/markets/{id}/reviews/stats` es público y devuelve:

```json
{
  "success": true,
  "data": {
    "totalReviews": 2,
    "averageRating": 4.5,
    "ratingDistribution": {"1": 0, "2": 0, "3": 0, "4": 1, "5": 1}
  }
}
```

La consulta conserva la compatibilidad legacy de Express: considera tanto
`entityType: "Market"` + `entity` como el campo antiguo `restaurant`.
