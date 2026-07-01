# Arquitectura erp-chat (DataLayer)

Documento maestro de arquitectura y roadmap MVP.

## Estado

| Fase | Estado |
|------|--------|
| Fase 1 — Stack MVP (API, Docker, dashboard básico) | **Completada** |
| Fase 2 — Setup Hub + integración Lumi | **Completada** |
| Fase 3 — Widget embebible en producción | **Completada** (loader FAB, config API, erpContext) |
| Fase 4 — Chat analítico híbrido avanzado | **En progreso** (RAG básico; pendiente: embeddings catálogo, hybrid fusionado, charts, golden gates) |
| Fase 5 — Multi-ERP y hardening | **Completada** (crypto, rate limit, Prometheus, Supabase REST, prod compose) |
| NL Engine — sidecar Vanna (text-to-SQL) | **Completada** (`services/nl-engine`, delegación desde Go API) |

## Contenido del plan

1. Resumen del producto (dashboard + widget)
2. Casos de uso
3. Arquitectura (Go, Nuxt, GoTrue, pgvector)
4. Estrategia de acceso a datos (directo vs Supabase)
5. Multi-tenant
6. Widget embebible
7. Chat analítico híbrido (SQL + RAG)
8. Roadmap 5 fases
9. Estructura del monorepo
10. Primer sprint técnico
11. Riesgos
12. Integración Lumi ↔ DataLayer
13. Mapeo de contexto y conectores ERP
14. GUI Setup Hub
15. Repositorio y workspace Cursor

## Integraciones (producción)

- GUI persistente: **Settings → Integraciones** (`/settings/integrations`) — conexión PG, test, discovery, mapeo de columnas.
- Documentación: [integrations.md](./integrations.md) (perfiles Docker/VPN/pooler, API keys, Lumi auto-provision).

## Setup Hub (GUI)

Flujo en `/setup/*`:

1. **welcome** — introducción
2. **connect** — credenciales PostgreSQL + test
3. **connector** — Lumi vs `generic_pg`
4. **discovery** — sync catálogo (`POST /data-sources/{id}/catalog/sync`)
5. **catalog** — aprobación batch de entidades
6. **kpis** — métricas predefinidas (Lumi)
7. **validate** — preguntas golden
8. **complete** — habilita chat (`POST /setup/complete`)

El chat queda bloqueado en producción hasta `setup_complete=true` (en dev `DEV_AUTH_BYPASS=true` omite el bloqueo).

## Integración Lumi

AdminEase (Lumi) se conecta vía app Django `backend/apps/datalayer/`:

| Endpoint Lumi | Endpoint erp-chat |
|---------------|-------------------|
| `POST /api/v1/datalayer/bootstrap/` | `POST /api/v1/integrations/lumi/bootstrap` |
| `POST /api/v1/datalayer/chat-token/` | `POST /api/v1/integrations/lumi/token` |
| `POST /api/v1/datalayer/catalog/sync/` | `POST /api/v1/integrations/lumi/events` |

Vistas SQL: schema `lumi_analytics` (migración `0001_lumi_analytics_views`).

Widget embebible en Lumi:

```html
<script src="http://localhost:8080/widget/v1/loader.js"
  data-widget-id="wk_demo"
  data-api-url="http://localhost:8080"
  data-app-url="http://localhost:3001"></script>
```

## Repositorio

- GitHub: https://github.com/Piuliss/erp-chat
- Local: `/Users/rbnetto/Projects/omayka.tech/erp-chat`
- Quickstart: `docs/architecture/quickstart.md`
