# Referencias OSS — erp-chat

Matriz de proyectos de referencia y qué se adoptó en cada fase del roadmap.

| Proyecto | URL | Fase | Qué adoptamos |
|----------|-----|------|----------------|
| **gptsql** | Patrón text-to-SQL con retry | Fase 1 | Reintento SQL ante error Postgres (nl-engine + Go `runSQL`), historial de sesión en prompts |
| **Vanna** | Text-to-SQL + RAG | Base | Sidecar `nl-engine` con generación SQL |
| **Chartbrew** | BI embed + charts guardados | Fase 3 | Flujo de producto: guardar chart desde chat, listado en settings, embed JS (no código React) |
| **pgvector** | Embeddings en Postgres | Base | `catalog_embeddings`, `document_chunks` |
| **Ollama** | LLM local | Base | Provider por defecto en dev |

## Fase 1 — Motor NL

- Retry hasta 2 veces con SQL fallido + mensaje de error en prompt.
- `conversation_history` en `AskRequest` (últimos 10 turnos).
- `sqlguard`: rechazo de `SELECT INTO`, `FOR UPDATE`, funciones volátiles (`pg_sleep`, etc.).
- GUI: hint `read_only_hint` en `connector_config`.

## Fase 2 — Integraciones

- `PATCH /api/v1/data-sources/{id}` (password opcional).
- Columnas con `include_in_queries: false` excluidas del schema NL.
- Componentes UI: `WizardSteps`, `DataTable`, `StatusBadge`.
- E2E: `e2e/tests/integrations-flow.spec.ts`.

## Fase 3 — BI guardado

- Tabla `saved_charts`, CRUD API versionada.
- UI: `/settings/charts`, botón «Guardar gráfico» en chat.
- `ChatVisualization`: modo readonly, pie/donut, export PNG.
- Embed: `GET /widget/v1/chart/{id}.js`, `GET /api/v1/saved-charts/{id}/embed`.

## Fase 4 — RAG CSV

- `POST /api/v1/documents/upload` (multipart CSV).
- Job `documents.reindex_all`.
- UI drag-drop en `/settings/documents`.

## Aurora + pgvector (futuro)

Para despliegue en AWS Aurora PostgreSQL con pgvector, ver el runbook de referencia:

- [aws-samples/aurora-postgresql-pgvector](https://github.com/aws-samples/aurora-postgresql-pgvector)

No implementado en este roadmap; documentado en [`integrations.md`](integrations.md).

## AdminEase (Lumi)

Lumi conecta vía `datalayer_api_key` y eventos M2M; **no requiere** la GUI erp-chat para operar. La GUI es para tenants/analistas que conectan PG directamente.
