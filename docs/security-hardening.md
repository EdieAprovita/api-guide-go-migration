# Hardening HTTP del servicio Go

El servidor Go aplica una política común antes de enrutar la API:

- headers `nosniff`, `DENY`, CSP mínima, `Referrer-Policy` y `Permissions-Policy`;
- `X-Correlation-ID` generado o propagado de forma segura;
- allowlist CORS con credenciales para orígenes explícitos;
- límite global de cuerpo (`MAX_BODY_BYTES`);
- rate limiting por IP alineado con Express: API `RATE_LIMIT_MAX`/15 minutos (100 por defecto), búsquedas 30 por minuto, auth 5 por 15 minutos y registro 3 por hora;
- rechazo opcional de tráfico no HTTPS con `REQUIRE_HTTPS`;
- cookies JWT `Secure` controladas por `SECURE_COOKIES`;
- respeto controlado de `X-Forwarded-*` con `TRUST_PROXY_HEADERS` (desactivado por defecto).

El rate limiter es local al proceso, igual que el comportamiento por defecto del
middleware de Express. Si hay varias réplicas, debe sustituirse por un almacén
distribuido antes de usarlo como límite global de producción.

Los endpoints `/health`, `/health/ready` y `/health/deep` quedan fuera del límite
para que los probes no puedan dejar la instancia no lista. Los handlers conservan
sus validaciones estrictas y límites específicos; el límite global no reemplaza la
validación de cada contrato.
