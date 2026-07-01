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

## Desarrollo

```bash
docker compose up -d --build   # stack aislado (solo erp-chat)
make up-lumi                   # + red infrastructure de AdminEase dev-infra
make pull-ollama-model         # descarga llama3.2 para chat local
curl http://localhost:8080/api/v1/health
```

Con Lumi local: primero `cd ../AdminEase && ./scripts/dev-infra.sh up -d`, luego `make up-lumi`. Ver [`docs/architecture/integrations.md`](docs/architecture/integrations.md#conexión-a-adminease-dev-infrash).

| Servicio | URL |
|----------|-----|
| API | http://localhost:8080 |
| Dashboard | http://localhost:3001 |
| Product DB | `localhost:5434` (user/db: `erpchat`) |
| Ollama | http://localhost:11434 |
| GoTrue | http://localhost:9999 |

**Tenant demo:** `11111111-1111-1111-1111-111111111111` (slug `demo`)

En dev, `DEV_AUTH_BYPASS=true` permite login vía `POST /api/v1/auth/login` con `{ "email", "tenant_id" }`.

Documentación: `docs/architecture/quickstart.md`, `docs/architecture/nl-engine.md`, `docs/architecture/llm-providers.md`, `docs/architecture/README.md` y [`docs/architecture/references.md`](docs/architecture/references.md).

## Licencia

Privado — Piuliss / omayka.tech
