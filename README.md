# erp-chat (DataLayer)

Plataforma **chat con datos** sobre PostgreSQL: dashboard analítico, text-to-SQL controlado, RAG con pgvector y widget embebible.

## Stack

- **Backend:** Go
- **Frontend:** Vue.js / Nuxt 3
- **Product DB:** PostgreSQL + pgvector
- **Auth (MVP):** GoTrue (Supabase Auth)
- **Infra:** Docker Compose

## Repos relacionados

| Repo | Ruta local | Rol |
|------|------------|-----|
| [AdminEase (Lumi)](../AdminEase) | `omayka.tech/AdminEase` | ERP de referencia; primer integrador vía conector Lumi |
| **erp-chat** | `omayka.tech/erp-chat` | Capa conversacional / analítica |

## Workspace Cursor

Abrir el workspace multi-root desde la carpeta padre:

```bash
cursor /Users/rbnetto/Projects/omayka.tech/omayka.tech.code-workspace
```

O en Cursor: **File → Open Workspace from File…** → `omayka.tech.code-workspace`.

## Desarrollo

> Scaffold completo (docker-compose, API Go, dashboard Nuxt) — ver plan de arquitectura en `docs/architecture/README.md`.

```bash
# Próximamente (Fase 1)
make up
make migrate
```

## Licencia

Privado — Piuliss / omayka.tech
