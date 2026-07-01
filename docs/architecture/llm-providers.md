# Proveedores LLM

erp-chat soporta varios providers en la **API Go** (RAG, resúmenes, fallback SQL). El sidecar **nl-engine** usa **Ollama** por separado (`OLLAMA_MODEL`).

## Variables de entorno

| Variable | Default | Uso |
|----------|---------|-----|
| `DEFAULT_LLM` | `ollama` | Provider activo: `ollama`, `minimax`, `openai` |
| `OLLAMA_URL` | `http://ollama:11434` | Base Ollama |
| `OLLAMA_MODEL` | `llama3.2` | Modelo chat Ollama |
| `MINIMAX_API_KEY` | — | API key (requerida para usar Minimax) |
| `MINIMAX_BASE_URL` | `https://api.minimax.io/v1` | Global; China: `https://api.minimaxi.com/v1` |
| `MINIMAX_CHAT_MODEL` | `MiniMax-M2.5` | Modelo chat/completions |
| `MINIMAX_EMBEDDING_MODEL` | `embo-01` | Embeddings RAG (API nativa; ver nota abajo) |
| `OPENAI_MODEL` | `gpt-4o-mini` | Modelo OpenAI-compatible |
| `OPENAI_EMBEDDING_MODEL` | `text-embedding-3-small` | Embeddings OpenAI |

## Modelos MiniMax (chat) — API 2026

Según [documentación oficial](https://platform.minimax.io/docs/api-reference/api-overview):

| Modelo | Contexto | Cuándo usarlo |
|--------|----------|----------------|
| **MiniMax-M3** | 1M | Máxima capacidad agentic, coding, contexto largo |
| **MiniMax-M2.7** | 204K | Razonamiento avanzado (~60 tps) |
| **MiniMax-M2.7-highspeed** | 204K | M2.7 más rápido (~100 tps) |
| **MiniMax-M2.5** | 204K | **Default recomendado** — balance calidad/valor |
| **MiniMax-M2.5-highspeed** | 204K | M2.5 más rápido |
| **MiniMax-M2.1** | 204K | Fuerte en código multilenguaje |
| **MiniMax-M2.1-highspeed** | 204K | M2.1 más rápido |
| **MiniMax-M2** | 204K | Agentic / reasoning |
| **M2-her** | 64K | Diálogo, role-play, multi-turn |

Los modelos M2.x/M3 pueden incluir razonamiento embebido en `content` (p. ej. `<think>…</think>`). erp-chat lo elimina automáticamente en `internal/llm/content.go` para **cualquier provider**, sin depender del nombre del modelo.

## Ejemplo `.env` con Minimax M3

```env
MINIMAX_API_KEY=sk-...
MINIMAX_BASE_URL=https://api.minimax.io/v1
MINIMAX_CHAT_MODEL=MiniMax-M3
DEFAULT_LLM=minimax
```

Reiniciar:

```bash
docker compose up -d --build api worker
```

## nl-engine (text-to-SQL)

Independiente de Minimax. Variables en servicio `nl-engine`:

```yaml
OLLAMA_URL: http://ollama:11434
OLLAMA_MODEL: llama3.2
```

Para SQL generativo con Minimax habría que extender `services/nl-engine` o desactivar nl-engine (`NL_ENGINE_URL=`).

## Embeddings RAG con Minimax

`MINIMAX_EMBEDDING_MODEL=embo-01` está cableado, pero la API de embeddings de Minimax **no es 100% OpenAI-compatible** (`texts` + `type` vs `input`). Si RAG falla con `DEFAULT_LLM=minimax`, mantener embeddings en Ollama:

```env
DEFAULT_LLM=minimax
# RAG/embeddings siguen usando el provider default; alternativa temporal:
DEFAULT_LLM=ollama
```

Implementación nativa embo-01 en Go queda como mejora futura.
