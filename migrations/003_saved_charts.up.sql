CREATE TABLE saved_charts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    sql_text TEXT,
    viz_type TEXT NOT NULL DEFAULT 'table',
    viz_spec JSONB NOT NULL DEFAULT '{}',
    snapshot_data JSONB,
    created_by_email TEXT,
    is_public BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_saved_charts_tenant ON saved_charts(tenant_id);
