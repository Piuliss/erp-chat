# NL Engine (Vanna sidecar)

Sidecar Python para text-to-SQL. Go API delega rutas `sql`/`hybrid` cuando `NL_ENGINE_URL` está configurado.

## Stack

- [Vanna 2.0](https://github.com/vanna-ai/vanna) `PostgresRunner` para ejecución
- [sqlglot](https://github.com/tobymao/sqlglot) validación AST read-only
- Ollama (`llama3.2`) generación y resumen

## Endpoints (internos)

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/health` | Health + `vanna_runner` flag |
| POST | `/internal/v1/context` | Sync catálogo Lumi/erp-chat por tenant |
| POST | `/internal/v1/ask` | Pregunta NL → SQL → respuesta |

Auth: header `X-NL-Engine-Key` (default `nl-engine-dev-key`).

## Flujo

```mermaid
sequenceDiagram
    participant Go as Go API
    participant NL as nl-engine
    participant O as Ollama
    participant PG as Customer PG

    Go->>NL: POST /internal/v1/context (catalog sync)
    Go->>NL: POST /internal/v1/ask (question + connection)
    NL->>O: generate SQL
    NL->>NL: sqlglot validate
    NL->>PG: execute SELECT
    NL->>O: summarize
    NL-->>Go: answer + sql + data
```

## Desarrollo

```bash
docker compose -f infra/docker/docker-compose.yml up -d --build nl-engine api ollama
docker compose -f infra/docker/docker-compose.yml exec api wget -qO- http://nl-engine:8000/health
```

El servicio **no expone puerto en el host** por defecto (evita conflictos con otros stacks). La API lo alcanza en `http://nl-engine:8000` dentro de la red Docker. Para debug local, descomentar `ports: ["18080:8000"]` en `docker-compose.yml`.
