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

```bash
cd /Users/rbnetto/Projects/omayka.tech/erp-chat
make up                  # levanta stack (API :8080, dashboard :3001, DB :5434)
make pull-ollama-model   # descarga llama3.2 para chat local
curl http://localhost:8080/api/v1/health
```

| Servicio | URL |
|----------|-----|
| API | http://localhost:8080 |
| Dashboard | http://localhost:3001 |
| Product DB | `localhost:5434` (user/db: `erpchat`) |
| Ollama | http://localhost:11434 |
| GoTrue | http://localhost:9999 |

**Tenant demo:** `11111111-1111-1111-1111-111111111111` (slug `demo`)

En dev, `DEV_AUTH_BYPASS=true` permite login vía `POST /api/v1/auth/login` con `{ "email", "tenant_id" }`.

Documentación: `docs/architecture/quickstart.md`, `docs/architecture/nl-engine.md` y `docs/architecture/README.md`.

## Licencia

Privado — Piuliss / omayka.tech
