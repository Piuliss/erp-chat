package jobs

import (
	"context"
	"encoding/json"
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Piuliss/erp-chat/internal/catalog"
	"github.com/Piuliss/erp-chat/internal/config"
	"github.com/Piuliss/erp-chat/internal/integrations/lumi"
	"github.com/Piuliss/erp-chat/internal/llm"
	"github.com/Piuliss/erp-chat/internal/rag"
)

type Processor struct {
	pool    *pgxpool.Pool
	cfg     config.Config
	catalog *catalog.Service
	rag     *rag.Service
	llm     *llm.Registry
}

func NewProcessor(pool *pgxpool.Pool, cfg config.Config, catalogSvc *catalog.Service, ragSvc *rag.Service, llmReg *llm.Registry) *Processor {
	return &Processor{pool: pool, cfg: cfg, catalog: catalogSvc, rag: ragSvc, llm: llmReg}
}

func (p *Processor) RunOnce(ctx context.Context) error {
	rows, err := p.pool.Query(ctx, `
		SELECT id, tenant_id, event_type, payload FROM integration_events
		WHERE processed_at IS NULL ORDER BY created_at LIMIT 10
	`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, tenantID uuid.UUID
		var eventType string
		var payload []byte
		if err := rows.Scan(&id, &tenantID, &eventType, &payload); err != nil {
			return err
		}
		if err := p.handleEvent(ctx, tenantID, eventType, payload); err != nil {
			log.Printf("event %s failed: %v", eventType, err)
		}
		_, _ = p.pool.Exec(ctx, `UPDATE integration_events SET processed_at=NOW() WHERE id=$1`, id)
	}
	return rows.Err()
}

func (p *Processor) handleEvent(ctx context.Context, tenantID uuid.UUID, eventType string, payload []byte) error {
	switch eventType {
	case "datalayer.catalog.sync_requested":
		var body struct {
			TenantSlug string                   `json:"tenant_slug"`
			Glossary   []lumi.GlossaryEntry       `json:"glossary"`
			Entities   []map[string]interface{} `json:"entities"`
		}
		if err := json.Unmarshal(payload, &body); err != nil {
			return err
		}
		if p.rag != nil && len(body.Glossary) > 0 {
			entries := make([]rag.GlossaryEntry, 0, len(body.Glossary))
			for _, g := range body.Glossary {
				entries = append(entries, rag.GlossaryEntry{Title: g.Title, Content: g.Content, Module: g.Module})
			}
			if err := rag.IndexGlossary(ctx, p.rag, tenantID, entries); err != nil {
				log.Printf("glossary index: %v", err)
			}
		}
		return nil
	case "catalog.embed":
		var body struct {
			TenantID uuid.UUID `json:"tenant_id"`
		}
		if err := json.Unmarshal(payload, &body); err != nil {
			return err
		}
		if p.catalog != nil && p.llm != nil {
			_, err := p.catalog.EmbedApprovedEntities(ctx, body.TenantID, p.llm, p.cfg.DefaultLLM)
			return err
		}
		return nil
	case "document.reindex":
		var body struct {
			DocumentID uuid.UUID `json:"document_id"`
		}
		if err := json.Unmarshal(payload, &body); err != nil {
			return err
		}
		return p.reindexDocument(ctx, tenantID, body.DocumentID)
	case "documents.reindex_all":
		return p.reindexAllDocuments(ctx, tenantID)
	default:
		return nil
	}
}

func (p *Processor) reindexDocument(ctx context.Context, tenantID, docID uuid.UUID) error {
	var title, path string
	err := p.pool.QueryRow(ctx, `
		SELECT title, file_path FROM documents WHERE id=$1 AND tenant_id=$2
	`, docID, tenantID).Scan(&title, &path)
	if err != nil {
		return err
	}
	if p.rag == nil {
		return nil
	}
	content := title
	if len(path) > 8 && path[:8] == "inline://" {
		content = path[8:]
	} else if len(path) > 6 && path[:6] == "csv://" {
		rows, qerr := p.pool.Query(ctx, `SELECT content FROM document_chunks WHERE document_id=$1 ORDER BY chunk_index`, docID)
		if qerr == nil {
			defer rows.Close()
			var parts []string
			for rows.Next() {
				var part string
				if err := rows.Scan(&part); err == nil {
					parts = append(parts, part)
				}
			}
			if len(parts) > 0 {
				content = strings.Join(parts, "\n")
			}
		}
	}
	_, _ = p.pool.Exec(ctx, `DELETE FROM document_chunks WHERE document_id=$1`, docID)
	return p.rag.IndexDocument(ctx, tenantID, docID, title, content)
}

func (p *Processor) reindexAllDocuments(ctx context.Context, tenantID uuid.UUID) error {
	rows, err := p.pool.Query(ctx, `SELECT id FROM documents WHERE tenant_id=$1`, tenantID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var docID uuid.UUID
		if err := rows.Scan(&docID); err != nil {
			return err
		}
		if err := p.reindexDocument(ctx, tenantID, docID); err != nil {
			log.Printf("reindex doc %s: %v", docID, err)
		}
	}
	return rows.Err()
}

func (p *Processor) Enqueue(ctx context.Context, tenantID uuid.UUID, eventType string, payload interface{}) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO integration_events(tenant_id, source, event_type, payload)
		VALUES($1, 'erp-chat', $2, $3)
	`, tenantID, eventType, raw)
	return err
}
