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


async def generate_sql(question: str, schema_context: str, module: str, entity_hint: str) -> str:
    prompt = f"""Generate a PostgreSQL SELECT query only.

Schema context (approved entities):
{schema_context}

Module focus: {module or 'any'}
Entity context: {entity_hint or 'none'}

User question: {question}

Rules: read-only SELECT or WITH, use lumi_analytics views when relevant, include LIMIT 1000."""
    raw = await complete(prompt, system="You are a SQL expert. Return ONLY the SQL query, no markdown.", temperature=0.1)
    return strip_sql_markdown(raw)


async def summarize(question: str, columns: list[str], row_count: int) -> str:
    prompt = f"Summarize in Spanish for a business user. Question: {question}. Rows: {row_count}. Columns: {columns}"
    return await complete(prompt, temperature=0.3)
