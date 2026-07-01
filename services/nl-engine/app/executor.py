"""Execute read-only SQL against tenant PostgreSQL (Vanna PostgresRunner when available)."""

from __future__ import annotations

import time
from typing import Any
from urllib.parse import quote_plus

from .sql_validate import validate_read_only

try:
    from vanna.integrations.postgres import PostgresRunner

    _VANNA = True
except ImportError:  # pragma: no cover
    PostgresRunner = None  # type: ignore[misc, assignment]
    _VANNA = False


def _schema_list(cfg: dict[str, Any]) -> list[str]:
    schemas = cfg.get("schema_allowlist") or ["public"]
    if isinstance(schemas, list):
        return [str(s).strip() for s in schemas if str(s).strip()]
    return [s.strip() for s in str(schemas).split(",") if s.strip()]


def connection_string(cfg: dict[str, Any]) -> str:
    user = quote_plus(str(cfg.get("username", "")))
    password = quote_plus(str(cfg.get("password", "")))
    host = cfg.get("host", "localhost")
    port = int(cfg.get("port") or 5432)
    db = cfg.get("database_name", "postgres")
    ssl = cfg.get("ssl_mode", "disable")
    # PgBouncer rejects search_path as a startup parameter; set after connect instead.
    return f"postgresql://{user}:{password}@{host}:{port}/{db}?sslmode={ssl}"


def _apply_search_path(conn: Any, schemas: list[str]) -> None:
    if not schemas:
        return
    from psycopg import sql

    with conn.cursor() as cur:
        cur.execute(
            sql.SQL("SET search_path TO {}").format(
                sql.SQL(", ").join(sql.Identifier(s) for s in schemas)
            )
        )


def execute_query(connection: dict[str, Any], sql: str) -> tuple[list[str], list[list[Any]], int, int]:
    vr = validate_read_only(sql)
    if not vr.valid:
        raise ValueError(vr.reason)
    cs = connection_string(connection)
    schemas = _schema_list(connection)
    start = time.time()

    # Prefer Vanna PostgresRunner when available; fall back to psycopg.
    if _VANNA and PostgresRunner is not None:
        try:
            runner = PostgresRunner(connection_string=cs)
            df = runner.run_sql(vr.sql)
            latency_ms = int((time.time() - start) * 1000)
            if df is not None and hasattr(df, "columns"):
                return list(df.columns), df.values.tolist(), len(df.values), latency_ms
        except Exception:  # noqa: BLE001
            pass

    import psycopg

    with psycopg.connect(cs) as conn:
        _apply_search_path(conn, schemas)
        with conn.cursor() as cur:
            cur.execute(vr.sql)
            rows_raw = cur.fetchall()
            columns = [d[0] for d in cur.description] if cur.description else []
    latency_ms = int((time.time() - start) * 1000)
    rows = [list(r) for r in rows_raw]
    return columns, rows, len(rows), latency_ms


def vanna_available() -> bool:
    return _VANNA
