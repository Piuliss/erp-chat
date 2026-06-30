package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/google/uuid"
)

func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	return Connect(ctx, databaseURL)
}

func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	_ = ctx
	return RunMigrations(pool, "migrations")
}

const DemoTenantID = "11111111-1111-1111-1111-111111111111"

func SeedDemoTenant(ctx context.Context, pool *pgxpool.Pool) error {
	demoID, err := uuid.Parse(DemoTenantID)
	if err != nil {
		return fmt.Errorf("parse demo tenant id: %w", err)
	}

	var tenantID uuid.UUID
	err = pool.QueryRow(ctx, `SELECT id FROM tenants WHERE slug = 'demo'`).Scan(&tenantID)
	if err == nil && tenantID != demoID {
		if _, err := pool.Exec(ctx, `DELETE FROM tenants WHERE slug = 'demo'`); err != nil {
			return err
		}
		err = fmt.Errorf("not found")
	}
	if err != nil {
		err = pool.QueryRow(ctx, `
			INSERT INTO tenants (id, name, slug, plan, settings)
			VALUES (
				$1, 'Demo Tenant', 'demo', 'starter',
				'{"onboarding":{"setup_complete":false,"current_step":"connect"}}'::jsonb
			)
			ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
			RETURNING id
		`, demoID).Scan(&tenantID)
		if err != nil {
			return err
		}
	}

	var widgetExists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM widgets WHERE public_key = 'wk_demo')`).Scan(&widgetExists); err != nil {
		return err
	}
	if widgetExists {
		return nil
	}

	var widgetID uuid.UUID
	err = pool.QueryRow(ctx, `
		INSERT INTO widgets (tenant_id, public_key, name, theme, context_extractors)
		VALUES ($1, 'wk_demo', 'Demo Widget', '{"primary":"#2563eb"}', '{"selectors":{"sku":"[data-product-sku]","productName":".product-title"}}')
		RETURNING id
	`, tenantID).Scan(&widgetID)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO widget_origins (widget_id, origin_pattern)
		VALUES ($1, '*')
		ON CONFLICT DO NOTHING
	`, widgetID)
	return err
}
