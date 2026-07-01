"""erp-chat NL engine — Vanna-powered text-to-SQL sidecar."""

from __future__ import annotations

import json
import os
from typing import Any

from fastapi import FastAPI, Header, HTTPException
from pydantic import BaseModel, Field

from .catalog import build_schema_context
from .executor import execute_query, vanna_available
from .llm import generate_sql, summarize

SERVICE_KEY = os.getenv("NL_ENGINE_SERVICE_KEY", "nl-engine-dev-key")
MAX_SQL_RETRIES = 2
tenant_contexts: dict[str, str] = {}

app = FastAPI(title="erp-chat NL Engine", version="0.1.0")


def verify_key(key: str | None) -> None:
    if key != SERVICE_KEY:
        raise HTTPException(status_code=403, detail="forbidden")


class ConnectionConfig(BaseModel):
    type: str = "direct"
    host: str
    port: int = 5432
    database_name: str
    username: str
    password: str = ""
    ssl_mode: str = "disable"
    schema_allowlist: list[str] = Field(default_factory=lambda: ["public"])


class ContextPayload(BaseModel):
    tenant_id: str
    entities: list[dict[str, Any]] = Field(default_factory=list)
    glossary: list[dict[str, Any]] | None = None


class HistoryMessage(BaseModel):
    role: str
    content: str


class AskRequest(BaseModel):
    tenant_id: str
    question: str
    module: str = ""
    schema_context: str = ""
    erp_context: dict[str, Any] | None = None
    connection: ConnectionConfig | None = None
    conversation_history: list[HistoryMessage] = Field(default_factory=list)


@app.get("/health")
def health() -> dict[str, Any]:
    return {"status": "ok", "engine": "nl-engine", "vanna_runner": vanna_available()}


@app.post("/internal/v1/context")
def sync_context(
    payload: ContextPayload,
    x_nl_engine_key: str | None = Header(default=None),
) -> dict[str, Any]:
    verify_key(x_nl_engine_key)
    tenant_contexts[payload.tenant_id] = build_schema_context(payload.entities, payload.glossary)
    return {"status": "ok", "entities": len(payload.entities), "context_chars": len(tenant_contexts[payload.tenant_id])}


@app.post("/internal/v1/ask")
async def ask(
    req: AskRequest,
    x_nl_engine_key: str | None = Header(default=None),
) -> dict[str, Any]:
    verify_key(x_nl_engine_key)
    schema_ctx = req.schema_context or tenant_contexts.get(req.tenant_id, "")
    if not schema_ctx:
        return {
            "route": "clarify",
            "answer_text": "No hay catálogo semántico para este tenant. Completa el Setup Hub o sincroniza desde Lumi.",
            "confidence": 0.3,
            "engine": "nl-engine",
        }
    if req.connection is None:
        return {
            "route": "sql",
            "answer_text": "No hay fuente de datos configurada para ejecutar la consulta.",
            "confidence": 0.4,
            "engine": "nl-engine",
        }

    entity_hint = ""
    if req.erp_context:
        entity_hint = json.dumps(req.erp_context.get("entity") or req.erp_context, ensure_ascii=False)

    history = [m.model_dump() for m in req.conversation_history]
    conn = req.connection.model_dump()
    sql_retries = 0
    failed_sql = ""
    error_message = ""
    sql_text = ""

    for attempt in range(MAX_SQL_RETRIES + 1):
        try:
            sql_text = await generate_sql(
                req.question,
                schema_ctx,
                req.module,
                entity_hint,
                conversation_history=history,
                failed_sql=failed_sql,
                error_message=error_message,
            )
            columns, rows, row_count, latency_ms = execute_query(conn, sql_text)
            answer = await summarize(req.question, columns, row_count, conversation_history=history)
            return {
                "route": "sql",
                "answer_text": answer or f"Consulta ejecutada: {row_count} filas.",
                "sql": {
                    "generated": sql_text,
                    "validated": True,
                    "explain_summary": f"{row_count} rows in {latency_ms}ms",
                },
                "data": {"columns": columns, "rows": rows, "row_count": row_count},
                "visualization": {"type": "table"},
                "confidence": 0.85,
                "engine": "nl-engine+vanna" if vanna_available() else "nl-engine",
                "sql_retries": sql_retries,
            }
        except ValueError as exc:
            return {
                "route": "sql",
                "answer_text": f"Consulta rechazada: {exc}",
                "sql": {"generated": sql_text, "validated": False},
                "confidence": 0.5,
                "engine": "nl-engine",
                "sql_retries": sql_retries,
            }
        except Exception as exc:  # noqa: BLE001
            if attempt >= MAX_SQL_RETRIES:
                return {
                    "route": "sql",
                    "answer_text": f"Error en NL engine tras reintentos: {exc}",
                    "sql": {"generated": sql_text, "validated": False},
                    "confidence": 0.4,
                    "engine": "nl-engine",
                    "sql_retries": sql_retries,
                }
            failed_sql = sql_text
            error_message = str(exc)
            sql_retries += 1

    return {
        "route": "sql",
        "answer_text": "No se pudo ejecutar la consulta.",
        "confidence": 0.3,
        "engine": "nl-engine",
    }
