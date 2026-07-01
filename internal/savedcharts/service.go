package savedcharts

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Chart struct {
	ID             uuid.UUID       `json:"id"`
	TenantID       uuid.UUID       `json:"tenant_id"`
	Title          string          `json:"title"`
	SQLText        string          `json:"sql_text,omitempty"`
	VizType        string          `json:"viz_type"`
	VizSpec        json.RawMessage `json:"viz_spec"`
	SnapshotData   json.RawMessage `json:"snapshot_data,omitempty"`
	CreatedByEmail string          `json:"created_by_email,omitempty"`
	IsPublic       bool            `json:"is_public"`
	CreatedAt      string          `json:"created_at"`
}

type CreateInput struct {
	Title          string
	SQLText        string
	VizType        string
	VizSpec        json.RawMessage
	SnapshotData   json.RawMessage
	CreatedByEmail string
	IsPublic       bool
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) Create(ctx context.Context, tenantID uuid.UUID, in CreateInput) (uuid.UUID, error) {
	id := uuid.New()
	if in.VizType == "" {
		in.VizType = "table"
	}
	if len(in.VizSpec) == 0 {
		in.VizSpec = []byte("{}")
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO saved_charts(id, tenant_id, title, sql_text, viz_type, viz_spec, snapshot_data, created_by_email, is_public)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, id, tenantID, in.Title, in.SQLText, in.VizType, in.VizSpec, in.SnapshotData, in.CreatedByEmail, in.IsPublic)
	return id, err
}

func (s *Service) List(ctx context.Context, tenantID uuid.UUID) ([]Chart, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, title, COALESCE(sql_text,''), viz_type, viz_spec, snapshot_data,
		       COALESCE(created_by_email,''), is_public, created_at::text
		FROM saved_charts WHERE tenant_id=$1 ORDER BY created_at DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Chart
	for rows.Next() {
		var c Chart
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Title, &c.SQLText, &c.VizType, &c.VizSpec, &c.SnapshotData, &c.CreatedByEmail, &c.IsPublic, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Service) Get(ctx context.Context, tenantID, id uuid.UUID) (Chart, error) {
	var c Chart
	err := s.pool.QueryRow(ctx, `
		SELECT id, tenant_id, title, COALESCE(sql_text,''), viz_type, viz_spec, snapshot_data,
		       COALESCE(created_by_email,''), is_public, created_at::text
		FROM saved_charts WHERE id=$1 AND tenant_id=$2
	`, id, tenantID).Scan(&c.ID, &c.TenantID, &c.Title, &c.SQLText, &c.VizType, &c.VizSpec, &c.SnapshotData, &c.CreatedByEmail, &c.IsPublic, &c.CreatedAt)
	return c, err
}

func (s *Service) GetPublic(ctx context.Context, id uuid.UUID) (Chart, error) {
	var c Chart
	err := s.pool.QueryRow(ctx, `
		SELECT id, tenant_id, title, COALESCE(sql_text,''), viz_type, viz_spec, snapshot_data,
		       COALESCE(created_by_email,''), is_public, created_at::text
		FROM saved_charts WHERE id=$1 AND is_public=true
	`, id).Scan(&c.ID, &c.TenantID, &c.Title, &c.SQLText, &c.VizType, &c.VizSpec, &c.SnapshotData, &c.CreatedByEmail, &c.IsPublic, &c.CreatedAt)
	return c, err
}

func (s *Service) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM saved_charts WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("chart not found")
	}
	return nil
}

func (s *Service) EmbedConfig(c Chart) map[string]interface{} {
	var data interface{}
	var spec interface{}
	_ = json.Unmarshal(c.SnapshotData, &data)
	_ = json.Unmarshal(c.VizSpec, &spec)
	return map[string]interface{}{
		"id":       c.ID.String(),
		"title":    c.Title,
		"viz_type": c.VizType,
		"viz_spec": spec,
		"data":     data,
	}
}
