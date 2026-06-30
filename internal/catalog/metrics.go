package catalog

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/Piuliss/erp-chat/internal/erpsemantic"
)

type Metric struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Name        string    `json:"name"`
	SQLTemplate string    `json:"sql_template"`
	Module      string    `json:"module"`
	Description string    `json:"description"`
	IsApproved  bool      `json:"is_approved"`
}

func (s *Service) SeedMetrics(ctx context.Context, tenantID uuid.UUID, defs []erpsemantic.MetricDef) (int, error) {
	count := 0
	for _, d := range defs {
		_, err := s.pool.Exec(ctx, `
			INSERT INTO catalog_metrics(tenant_id, name, sql_template, module, description, is_approved)
			VALUES($1,$2,$3,$4,$5,true)
			ON CONFLICT (tenant_id, name) DO UPDATE SET
				sql_template=EXCLUDED.sql_template, module=EXCLUDED.module,
				description=EXCLUDED.description, is_approved=true
		`, tenantID, d.Name, d.SQLTemplate, d.Module, d.Description)
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func (s *Service) ListMetrics(ctx context.Context, tenantID uuid.UUID, approvedOnly bool) ([]Metric, error) {
	q := `SELECT id, tenant_id, name, sql_template, COALESCE(module,''), COALESCE(description,''), is_approved
	      FROM catalog_metrics WHERE tenant_id=$1`
	if approvedOnly {
		q += ` AND is_approved=true`
	}
	q += ` ORDER BY name`
	rows, err := s.pool.Query(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Metric
	for rows.Next() {
		var m Metric
		if err := rows.Scan(&m.ID, &m.TenantID, &m.Name, &m.SQLTemplate, &m.Module, &m.Description, &m.IsApproved); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Service) MetricsCount(ctx context.Context, tenantID uuid.UUID) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM catalog_metrics WHERE tenant_id=$1 AND is_approved=true`, tenantID).Scan(&n)
	return n, err
}

func (s *Service) MatchMetric(ctx context.Context, tenantID uuid.UUID, question string) (*Metric, error) {
	lower := strings.ToLower(question)
	metrics, err := s.ListMetrics(ctx, tenantID, true)
	if err != nil {
		return nil, err
	}
	for _, m := range metrics {
		name := strings.ToLower(m.Name)
		desc := strings.ToLower(m.Description)
		if strings.Contains(lower, name) || (desc != "" && strings.Contains(lower, desc)) {
			cp := m
			return &cp, nil
		}
		if strings.Contains(lower, strings.ReplaceAll(name, "_", " ")) {
			cp := m
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("no metric match")
}
