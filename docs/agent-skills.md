# Skills para los agentes del proyecto

Los perfiles ejecutables están en `.codex/agents/`. Las skills son guías que el agente carga cuando la tarea las necesita; no se deben cargar todas para cada cambio.

| Perfil | Skills útiles | Uso en este repo |
| --- | --- | --- |
| `api_orquestador` | `planning-and-task-breakdown`, `documentation-and-adrs` | Ordenar dependencias, criterios de aceptación y decisiones que cambian el contrato o la arquitectura. |
| `api_arquitectura` | `anatomy`, `gitnexus-impact-analysis`, `archify` | Trazar rutas, repositorios y efectos; usar `archify` solo al producir o actualizar diagramas. Confirmar que GitNexus indexó este repo antes de confiar en sus datos. |
| `api_producto` | `product-design:audit`, `product-design:index` | Revisar tareas y contratos API. Este repositorio no tiene cliente UI, así que estas skills no prueban una interfaz inexistente. |
| `api_implementador` | `systematic-debugging`, `test-driven-development`, `source-driven-development` | Reproducir causa, añadir una prueba del comportamiento y alinear cambios con contratos/código existente. |
| `api_revisor` | `gitnexus-impact-analysis`, `codex-security:assess-patch-risk` | Revisar callers, compatibilidad, autorización, persistencia y riesgos del diff. |
| `api_qa` | `test-driven-development`, `systematic-debugging`, `codex-security:validation` | Definir checks de comportamiento, investigar fallos y validar hallazgos de seguridad cuando aplique. |

Rutas consultadas en la instalación global:

- `/Users/EACM/.codex/skills/planning-and-task-breakdown/SKILL.md`
- `/Users/EACM/.codex/skills/documentation-and-adrs/SKILL.md`
- `/Users/EACM/.agents/skills/anatomy/SKILL.md`
- `/Users/EACM/.codex/skills/gitnexus-impact-analysis/SKILL.md`
- `/Users/EACM/.codex/skills/archify/SKILL.md`
- `/Users/EACM/.codex/plugins/cache/openai-curated-remote/product-design/0.1.57/skills/audit/SKILL.md`
- `/Users/EACM/.codex/plugins/cache/openai-curated-remote/product-design/0.1.57/skills/index/SKILL.md`
- `/Users/EACM/.agents/skills/systematic-debugging/SKILL.md`
- `/Users/EACM/.codex/skills/test-driven-development/SKILL.md`
- `/Users/EACM/.codex/skills/source-driven-development/SKILL.md`
- `/Users/EACM/.codex/plugins/cache/openai-curated-remote/codex-security/0.1.34/skills/assess-patch-risk/SKILL.md`
- `/Users/EACM/.codex/plugins/cache/openai-curated-remote/codex-security/0.1.34/skills/validation/SKILL.md`
