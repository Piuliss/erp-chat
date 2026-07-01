package catalog

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Piuliss/erp-chat/internal/connectors"
	"github.com/Piuliss/erp-chat/internal/datasource"
)

type Service struct {
	pool       *pgxpool.Pool
	connectors *connectors.Registry
}

func NewService(pool *pgxpool.Pool, reg *connectors.Registry) *Service {
	return &Service{pool: pool, connectors: reg}
}

type Entity struct {
	ID           uuid.UUID       `json:"id"`
	TenantID     uuid.UUID       `json:"tenant_id"`
	DataSourceID *uuid.UUID      `json:"data_source_id,omitempty"`
	EntityType   string          `json:"entity_type"`
	SchemaName   string          `json:"schema_name"`
	TableName    string          `json:"table_name"`
	BusinessName string          `json:"business_name"`
	Module       string          `json:"module"`
	Description  string          `json:"description"`
	Synonyms     []string        `json:"synonyms"`
	Columns      json.RawMessage `json:"columns"`
	Status       string          `json:"status"`
	IsPII        bool            `json:"is_pii"`
}

func (s *Service) SyncFromDataSource(ctx context.Context, tenantID, dataSourceID uuid.UUID, encKey string) (int, error) {
	var cfg datasource.SourceConfig
	var connectorType string
	cfg.EncryptionKey = encKey
	err := s.pool.QueryRow(ctx, `
		SELECT type, host, port, database_name, username, password_encrypted, ssl_mode,
		       schema_allowlist, connector_type, connector_config
		FROM data_sources WHERE id=$1 AND tenant_id=$2
	`, dataSourceID, tenantID).Scan(&cfg.Type, &cfg.Host, &cfg.Port, &cfg.DatabaseName, &cfg.Username, &cfg.PasswordStored, &cfg.SSLMode, &cfg.SchemaAllowlist, &connectorType, &cfg.ConnectorConfig)
	if err != nil {
		return 0, err
	}

	driver, err := datasource.OpenDriver(ctx, cfg)
	if err != nil {
		return 0, err
	}
	if closer, ok := driver.(interface{ Close() }); ok {
		defer closer.Close()
	}

	schemas := cfg.SchemaAllowlist
	if len(schemas) == 0 {
		schemas = []string{"public"}
	}
	tables, err := driver.ListTables(ctx, schemas)
	if err != nil {
		return 0, err
	}

	connector := s.connectors.Get(connectorType)
	entities := connector.ApplySemanticLayer(tables)

	count := 0
	for _, e := range entities {
		colsJSON, _ := json.Marshal(e.Columns)
		synonyms := e.Synonyms
		if synonyms == nil {
			synonyms = []string{}
		}
		_, err := s.pool.Exec(ctx, `
			INSERT INTO catalog_entities (
				tenant_id, data_source_id, entity_type, schema_name, table_name,
				business_name, module, description, synonyms, columns, status
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			ON CONFLICT (tenant_id, data_source_id, schema_name, table_name)
			DO UPDATE SET business_name=EXCLUDED.business_name, module=EXCLUDED.module,
				description=EXCLUDED.description, synonyms=EXCLUDED.synonyms,
				columns=EXCLUDED.columns, status=EXCLUDED.status, updated_at=NOW()
		`, tenantID, dataSourceID, e.EntityType, e.SchemaName, e.TableName,
			e.BusinessName, e.Module, e.Description, synonyms, colsJSON, e.Status)
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func (s *Service) ListEntities(ctx context.Context, tenantID uuid.UUID, status, module string) ([]Entity, error) {
	q := `
		SELECT id, tenant_id, data_source_id, entity_type, schema_name, table_name,
		       COALESCE(business_name,''), COALESCE(module,''), COALESCE(description,''),
		       synonyms, columns, status, is_pii
		FROM catalog_entities WHERE tenant_id=$1
	`
	args := []interface{}{tenantID}
	n := 2
	if status != "" {
		q += fmt.Sprintf(" AND status=$%d", n)
		args = append(args, status)
		n++
	}
	if module != "" {
		q += fmt.Sprintf(" AND module=$%d", n)
		args = append(args, module)
	}
	q += " ORDER BY module, schema_name, table_name"

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Entity
	for rows.Next() {
		var e Entity
		if err := rows.Scan(&e.ID, &e.TenantID, &e.DataSourceID, &e.EntityType, &e.SchemaName,
			&e.TableName, &e.BusinessName, &e.Module, &e.Description, &e.Synonyms, &e.Columns, &e.Status, &e.IsPII); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (s *Service) ExportEntityMaps(ctx context.Context, tenantID uuid.UUID) ([]map[string]interface{}, error) {
	ents, err := s.ListEntities(ctx, tenantID, "", "")
	if err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0, len(ents))
	for _, e := range ents {
		var cols interface{}
		_ = json.Unmarshal(e.Columns, &cols)
		out = append(out, map[string]interface{}{
			"entity_type":   e.EntityType,
			"schema_name":   e.SchemaName,
			"table_name":    e.TableName,
			"business_name": e.BusinessName,
			"module":        e.Module,
			"description":   e.Description,
			"status":        e.Status,
			"synonyms":      e.Synonyms,
			"columns":       cols,
		})
	}
	return out, nil
}

func (s *Service) UpdateEntity(ctx context.Context, tenantID, entityID uuid.UUID, description, businessName string, status string, isPII bool) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE catalog_entities SET description=$1, business_name=$2, status=$3, is_pii=$4, updated_at=NOW()
		WHERE id=$5 AND tenant_id=$6
	`, description, businessName, status, isPII, entityID, tenantID)
	return err
}

func (s *Service) GetEntity(ctx context.Context, tenantID, entityID uuid.UUID) (Entity, error) {
	var e Entity
	err := s.pool.QueryRow(ctx, `
		SELECT id, tenant_id, data_source_id, entity_type, schema_name, table_name,
		       business_name, module, description, synonyms, columns, status, is_pii
		FROM catalog_entities WHERE id=$1 AND tenant_id=$2
	`, entityID, tenantID).Scan(
		&e.ID, &e.TenantID, &e.DataSourceID, &e.EntityType, &e.SchemaName, &e.TableName,
		&e.BusinessName, &e.Module, &e.Description, &e.Synonyms, &e.Columns, &e.Status, &e.IsPII,
	)
	return e, err
}

func (s *Service) UpdateEntityMapping(ctx context.Context, tenantID, entityID uuid.UUID, businessName, description, module string, columns json.RawMessage, synonyms []string) error {
	if synonyms == nil {
		synonyms = []string{}
	}
	if len(columns) == 0 {
		columns = []byte("[]")
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE catalog_entities
		SET business_name=$1, description=$2, module=$3, columns=$4, synonyms=$5,
		    status=CASE WHEN status='discovered' THEN 'mapped' ELSE status END,
		    updated_at=NOW()
		WHERE id=$6 AND tenant_id=$7
	`, businessName, description, module, columns, synonyms, entityID, tenantID)
	return err
}

func (s *Service) ApproveBatch(ctx context.Context, tenantID uuid.UUID, ids []uuid.UUID) (int, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE catalog_entities SET status='approved', updated_at=NOW()
		WHERE tenant_id=$1 AND id = ANY($2)
	`, tenantID, ids)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (s *Service) ApprovedCount(ctx context.Context, tenantID uuid.UUID) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM catalog_entities WHERE tenant_id=$1 AND status='approved'`, tenantID).Scan(&n)
	return n, err
}

func (s *Service) ImportLumiEntities(ctx context.Context, tenantID uuid.UUID, entities []map[string]interface{}) (int, error) {
	if len(entities) == 0 {
		return 0, nil
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM catalog_entities WHERE tenant_id=$1 AND data_source_id IS NULL`, tenantID); err != nil {
		return 0, err
	}
	count := 0
	for _, raw := range entities {
		schemaName, _ := raw["schema_name"].(string)
		tableName, _ := raw["table_name"].(string)
		if schemaName == "" || tableName == "" {
			continue
		}
		entityType, _ := raw["entity_type"].(string)
		if entityType == "" {
			entityType = "table"
		}
		businessName, _ := raw["business_name"].(string)
		module, _ := raw["module"].(string)
		description, _ := raw["description"].(string)
		status, _ := raw["status"].(string)
		if status == "" {
			status = "mapped"
		}
		colsJSON, _ := json.Marshal(raw["columns"])
		if string(colsJSON) == "null" {
			colsJSON = []byte("[]")
		}
		_, err := s.pool.Exec(ctx, `
			INSERT INTO catalog_entities (
				tenant_id, data_source_id, entity_type, schema_name, table_name,
				business_name, module, description, synonyms, columns, status
			) VALUES ($1, NULL, $2, $3, $4, $5, $6, $7, '{}', $8, $9)
		`, tenantID, entityType, schemaName, tableName, businessName, module, description, colsJSON, status)
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func (s *Service) BuildSchemaContext(ctx context.Context, tenantID uuid.UUID, module string, limit int, allowedTables map[string]bool) (string, error) {
	if limit <= 0 {
		limit = 8
	}
	entities, err := s.ListEntities(ctx, tenantID, "approved", module)
	if err != nil {
		return "", err
	}
	var filtered []Entity
	for _, e := range entities {
		key := e.SchemaName + "." + e.TableName
		if allowedTables != nil && len(allowedTables) > 0 && !allowedTables[key] && !allowedTables[e.TableName] {
			continue
		}
		filtered = append(filtered, e)
	}
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	var b string
	for _, e := range filtered {
		b += formatEntitySchemaLine(e) + "\n"
	}
	return b, nil
}
