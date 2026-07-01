"""Tests for NL engine SQL retry and history."""

from __future__ import annotations

import pytest

from app.llm import generate_sql, summarize


@pytest.mark.asyncio
async def test_generate_sql_includes_retry_block(monkeypatch):
    captured = []

    async def fake_complete(prompt, system="", temperature=0.1):
        captured.append(prompt)
        return "SELECT 1"

    monkeypatch.setattr("app.llm.complete", fake_complete)
    await generate_sql(
        "total sales",
        "schema ctx",
        "sales",
        "",
        failed_sql="SELECT bad",
        error_message="column bad does not exist",
    )
    assert "Failed SQL" in captured[0]
    assert "column bad does not exist" in captured[0]


@pytest.mark.asyncio
async def test_summarize_includes_history(monkeypatch):
    captured = []

    async def fake_complete(prompt, system="", temperature=0.1):
        captured.append(prompt)
        return "Resumen"

    monkeypatch.setattr("app.llm.complete", fake_complete)
    await summarize(
        "ventas por mes",
        ["month", "total"],
        3,
        conversation_history=[{"role": "user", "content": "ventas totales"}],
    )
    assert "ventas totales" in captured[0]
