package chat

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func LogQuery(ctx context.Context, pool *pgxpool.Pool, tenantID, messageID uuid.UUID, route, sqlText string, latencyMs, rowCount int, provider string) {
	if pool == nil || sqlText == "" {
		return
	}
	_, _ = pool.Exec(ctx, `
		INSERT INTO query_audit_logs(tenant_id, message_id, sql_text, route, latency_ms, row_count, llm_provider)
		VALUES($1,$2,$3,$4,$5,$6,$7)
	`, tenantID, messageID, sqlText, route, latencyMs, rowCount, provider)
}
