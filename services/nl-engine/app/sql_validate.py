"""SQL validation via sqlglot AST (read-only guardrails)."""

from __future__ import annotations

import re
from dataclasses import dataclass

import sqlglot
from sqlglot import exp

FORBIDDEN = re.compile(
    r"\b(INSERT|UPDATE|DELETE|DROP|ALTER|CREATE|TRUNCATE|COPY|GRANT|REVOKE|EXECUTE|CALL)\b",
    re.I,
)

ALLOWED_SCHEMAS = {"public", "lumi_analytics", "datalayer"}


@dataclass
class ValidationResult:
    valid: bool
    sql: str
    reason: str = ""


def validate_read_only(sql: str, default_limit: int = 1000) -> ValidationResult:
    sql = (sql or "").strip()
    if not sql:
        return ValidationResult(False, sql, "empty sql")
    if ";" in sql.strip().rstrip(";"):
        return ValidationResult(False, sql, "multiple statements not allowed")
    if FORBIDDEN.search(sql):
        return ValidationResult(False, sql, "forbidden keyword detected")
    try:
        parsed = sqlglot.parse_one(sql, read="postgres")
    except Exception as exc:  # noqa: BLE001
        return ValidationResult(False, sql, f"parse error: {exc}")
    if not isinstance(parsed, (exp.Select, exp.Union)):
        return ValidationResult(False, sql, "only SELECT/WITH allowed")
    upper = sql.upper()
    if "LIMIT" not in upper and default_limit > 0:
        sql = f"{sql.rstrip(';')} LIMIT {default_limit}"
    return ValidationResult(True, sql)
