package catalog

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"

	"github.com/Piuliss/erp-chat/internal/llm"
)

func (s *Service) EmbedApprovedEntities(ctx context.Context, tenantID uuid.UUID, reg *llm.Registry, provider string) (int, error) {
	ents, err := s.ListEntities(ctx, tenantID, "approved", "")
	if err != nil {
		return 0, err
	}
	if len(ents) == 0 {
		return 0, nil
	}
	texts := make([]string, 0, len(ents))
	for _, e := range ents {
		texts = append(texts, entityEmbedText(e))
	}
	vecs, err := reg.Embed(ctx, provider, texts)
	if err != nil {
		return 0, err
	}
	_, _ = s.pool.Exec(ctx, `DELETE FROM catalog_embeddings WHERE tenant_id=$1`, tenantID)
	count := 0
	for i, e := range ents {
		var vec pgvector.Vector
		if i < len(vecs) && len(vecs[i]) > 0 {
			vec = pgvector.NewVector(vecs[i])
		}
		_, err := s.pool.Exec(ctx, `
			INSERT INTO catalog_embeddings(tenant_id, entity_id, text_indexed, embedding, embedding_model)
			VALUES($1,$2,$3,$4,$5)
		`, tenantID, e.ID, texts[i], vec, provider)
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func entityEmbedText(e Entity) string {
	syn := strings.Join(e.Synonyms, ", ")
	return fmt.Sprintf("%s %s.%s (%s) module=%s %s synonyms=%s", e.BusinessName, e.SchemaName, e.TableName, e.EntityType, e.Module, e.Description, syn)
}

func (s *Service) BuildSchemaContextVector(ctx context.Context, tenantID uuid.UUID, module, question string, limit int, reg *llm.Registry, provider string, allowedTables map[string]bool) (string, error) {
	if limit <= 0 {
		limit = 8
	}
	if reg == nil {
		return s.BuildSchemaContext(ctx, tenantID, module, limit, allowedTables)
	}
	vecs, err := reg.Embed(ctx, provider, []string{question})
	if err != nil || len(vecs) == 0 || len(vecs[0]) == 0 {
		return s.BuildSchemaContext(ctx, tenantID, module, limit, allowedTables)
	}
	vec := pgvector.NewVector(vecs[0])
	rows, err := s.pool.Query(ctx, `
		SELECT ce.text_indexed, ce.entity_id,
		       1 - (ce.embedding <=> $1) AS score
		FROM catalog_embeddings ce
		JOIN catalog_entities e ON e.id = ce.entity_id
		WHERE ce.tenant_id = $2 AND e.status = 'approved' AND ce.embedding IS NOT NULL
		ORDER BY ce.embedding <=> $1
		LIMIT $3
	`, vec, tenantID, limit*2)
	if err != nil {
		return s.BuildSchemaContext(ctx, tenantID, module, limit, allowedTables)
	}
	defer rows.Close()
	var b strings.Builder
	n := 0
	for rows.Next() {
		var text string
		var entityID uuid.UUID
		var score float64
		if err := rows.Scan(&text, &entityID, &score); err != nil {
			return "", err
		}
		if module != "" {
			var entModule string
			_ = s.pool.QueryRow(ctx, `SELECT COALESCE(module,'') FROM catalog_entities WHERE id=$1`, entityID).Scan(&entModule)
			if entModule != "" && entModule != module {
				continue
			}
		}
		if allowedTables != nil {
			var schema, table string
			_ = s.pool.QueryRow(ctx, `SELECT schema_name, table_name FROM catalog_entities WHERE id=$1`, entityID).Scan(&schema, &table)
			key := schema + "." + table
			if len(allowedTables) > 0 && !allowedTables[key] && !allowedTables[table] {
				continue
			}
		}
		b.WriteString("- ")
		b.WriteString(text)
		b.WriteString("\n")
		n++
		if n >= limit {
			break
		}
	}
	if n == 0 {
		return s.BuildSchemaContext(ctx, tenantID, module, limit, allowedTables)
	}
	return b.String(), nil
}

// Pool exposes pg pool for jobs package.
func (s *Service) Pool() *pgxpool.Pool { return s.pool }
