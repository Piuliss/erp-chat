-- Integration API keys for M2M service access (Docker/VPN PG connectors, Lumi, etc.)
CREATE TABLE integration_api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    key_prefix TEXT NOT NULL,
    key_hash TEXT NOT NULL,
    scopes TEXT[] NOT NULL DEFAULT '{}',
    connection_profile JSONB NOT NULL DEFAULT '{}',
    expires_at TIMESTAMPTZ,
    is_active BOOLEAN NOT NULL DEFAULT true,
    revoked_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    last_used_ip TEXT,
    created_by_email TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_integration_api_keys_prefix_active
    ON integration_api_keys (key_prefix)
    WHERE is_active = true AND revoked_at IS NULL;

CREATE INDEX idx_integration_api_keys_tenant
    ON integration_api_keys (tenant_id)
    WHERE is_active = true AND revoked_at IS NULL;
