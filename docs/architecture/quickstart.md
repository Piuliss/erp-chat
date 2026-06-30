# erp-chat — Quickstart

## Requisitos

- Docker + Docker Compose
- (Opcional) OpenAI API key para embeddings/cloud LLM

## Levantar stack

```bash
make up
make pull-ollama-model   # primera vez: descarga llama3.2
```

Servicios:

| Servicio | URL |
|---|---|
| API | http://localhost:8080 |
| Dashboard | http://localhost:3001 |
| PostgreSQL | localhost:5434 |
| GoTrue | http://localhost:9999 |
| Ollama | http://localhost:11434 |

## Primer uso

1. Abrir http://localhost:3001/login
2. Login con tenant slug `demo`
3. Completar Setup Hub: conectar PG → discovery → aprobar catálogo → complete
4. Ir a `/chat` y preguntar en lenguaje natural

## Widget embebible

```html
<script src="http://localhost:8080/widget/v1/loader.js"
  data-widget-id="wk_demo"
  data-api-url="http://localhost:8080"
  data-app-url="http://localhost:3001"></script>
```

## Dev local (sin Docker para API)

```bash
export DATABASE_URL=postgres://erpchat:erpchat@localhost:5434/erpchat?sslmode=disable
export JWT_SECRET=super-secret-jwt-token-with-at-least-32-characters-long
export GOTRUE_JWT_SECRET=$JWT_SECRET
export DEV_AUTH_BYPASS=true
go run ./cmd/api
cd apps/dashboard && npm install && npm run dev
```

## Integración Lumi

Ver `docs/integrations/DATALAYER_CONNECTOR.md` en AdminEase y endpoint `POST /api/v1/integrations/lumi/token`.
