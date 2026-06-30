"""Build semantic context text from erp-chat catalog entities."""

from __future__ import annotations

from typing import Any


def build_schema_context(entities: list[dict[str, Any]], glossary: list[dict[str, Any]] | None = None) -> str:
    lines: list[str] = []
    for e in entities:
        schema = e.get("schema_name", "public")
        table = e.get("table_name", "")
        if not table:
            continue
        business = e.get("business_name") or table
        module = e.get("module") or ""
        desc = e.get("description") or ""
        status = e.get("status") or ""
        lines.append(f"- {schema}.{table} ({business}) module={module} status={status}: {desc}")
        cols = e.get("columns") or []
        if isinstance(cols, list) and cols:
            col_bits = []
            for c in cols[:12]:
                if isinstance(c, dict):
                    col_bits.append(f"{c.get('name', '?')}:{c.get('data_type', '?')}")
            if col_bits:
                lines.append(f"  columns: {', '.join(col_bits)}")
    if glossary:
        lines.append("\nGlossary:")
        for g in glossary:
            title = g.get("title", "")
            content = g.get("content", "")
            if title:
                lines.append(f"- {title}: {content}")
    return "\n".join(lines)
