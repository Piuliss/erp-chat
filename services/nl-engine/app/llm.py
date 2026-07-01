"""Ollama HTTP client for SQL generation and summarization."""

from __future__ import annotations

import os
import re

import httpx

OLLAMA_URL = os.getenv("OLLAMA_URL", "http://ollama:11434")
OLLAMA_MODEL = os.getenv("OLLAMA_MODEL", "llama3.2")


async def complete(prompt: str, system: str = "", temperature: float = 0.1) -> str:
    messages = []
    if system:
        messages.append({"role": "system", "content": system})
    messages.append({"role": "user", "content": prompt})
    async with httpx.AsyncClient(timeout=120.0) as client:
        resp = await client.post(
            f"{OLLAMA_URL.rstrip('/')}/api/chat",
            json={"model": OLLAMA_MODEL, "messages": messages, "stream": False, "options": {"temperature": temperature}},
        )
        resp.raise_for_status()
        return resp.json().get("message", {}).get("content", "")


def strip_sql_markdown(text: str) -> str:
    text = text.strip()
    text = re.sub(r"^```sql\s*", "", text, flags=re.I)
    text = re.sub(r"^```\s*", "", text)
    text = re.sub(r"\s*```$", "", text)
    return text.strip()


async def generate_sql(
    question: str,
    schema_context: str,
    module: str,
    entity_hint: str,
    conversation_history: list[dict[str, str]] | None = None,
    failed_sql: str = "",
    error_message: str = "",
) -> str:
    history_block = ""
    if conversation_history:
        lines = []
        for m in conversation_history[-10:]:
            role = m.get("role", "user")
            content = m.get("content", "")
            if content:
                lines.append(f"{role}: {content}")
        if lines:
            history_block = "Recent conversation:\n" + "\n".join(lines) + "\n\n"

    retry_block = ""
    if failed_sql and error_message:
        retry_block = f"""
The previous SQL failed. Fix it.

Failed SQL:
{failed_sql}

PostgreSQL error:
{error_message}

"""

    prompt = f"""{history_block}{retry_block}Generate a PostgreSQL SELECT query only.

Schema context (approved entities):
{schema_context}

Module focus: {module or 'any'}
Entity context: {entity_hint or 'none'}

User question: {question}

Rules: read-only SELECT or WITH, use lumi_analytics views when relevant, include LIMIT 1000."""
    raw = await complete(prompt, system="You are a SQL expert. Return ONLY the SQL query, no markdown.", temperature=0.1)
    return strip_sql_markdown(raw)


async def summarize(
    question: str,
    columns: list[str],
    row_count: int,
    conversation_history: list[dict[str, str]] | None = None,
) -> str:
    history_block = ""
    if conversation_history:
        lines = [f"{m.get('role', 'user')}: {m.get('content', '')}" for m in conversation_history[-6:] if m.get("content")]
        if lines:
            history_block = "Context:\n" + "\n".join(lines) + "\n"
    prompt = f"{history_block}Summarize in Spanish for a business user. Question: {question}. Rows: {row_count}. Columns: {columns}"
    return await complete(prompt, temperature=0.3)
