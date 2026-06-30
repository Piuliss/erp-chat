package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"

	"github.com/Piuliss/erp-chat/internal/llm"
)

type ChunkResult struct {
	ID      uuid.UUID
	Title   string
	Content string
	Score   float64
}

type Service struct {
	pool     *pgxpool.Pool
	llm      *llm.Registry
	provider string
}

func NewService(pool *pgxpool.Pool, reg *llm.Registry, provider string) *Service {
	return &Service{pool: pool, llm: reg, provider: provider}
}

func (s *Service) IndexDocument(ctx context.Context, tenantID, docID uuid.UUID, title, content string) error {
	parts := chunkText(content, 800, 80)
	vecs, err := s.llm.Embed(ctx, s.provider, parts)
	if err != nil {
		return err
	}
	for i, part := range parts {
		var vec pgvector.Vector
		if i < len(vecs) && len(vecs[i]) > 0 {
			vec = pgvector.NewVector(vecs[i])
		}
		_, err := s.pool.Exec(ctx, `
			INSERT INTO document_chunks(tenant_id, document_id, chunk_index, content, embedding, tags)
			VALUES($1,$2,$3,$4,$5,$6)
		`, tenantID, docID, i, part, vec, []string{title})
		if err != nil {
			return err
		}
	}
	_, err = s.pool.Exec(ctx, `UPDATE documents SET status='indexed' WHERE id=$1`, docID)
	return err
}

func (s *Service) Search(ctx context.Context, tenantID uuid.UUID, query string, limit int) ([]ChunkResult, error) {
	if limit <= 0 {
		limit = 5
	}
	vecs, err := s.llm.Embed(ctx, s.provider, []string{query})
	if err != nil {
		return nil, err
	}
	if len(vecs) == 0 || len(vecs[0]) == 0 {
		return s.keywordSearch(ctx, tenantID, query, limit)
	}
	vec := pgvector.NewVector(vecs[0])
	rows, err := s.pool.Query(ctx, `
		SELECT dc.id, COALESCE(d.title,''), dc.content,
		       1 - (dc.embedding <=> $1) AS score
		FROM document_chunks dc
		JOIN documents d ON d.id = dc.document_id
		WHERE dc.tenant_id = $2 AND dc.embedding IS NOT NULL
		ORDER BY dc.embedding <=> $1
		LIMIT $3
	`, vec, tenantID, limit)
	if err != nil {
		return s.keywordSearch(ctx, tenantID, query, limit)
	}
	defer rows.Close()
	var out []ChunkResult
	for rows.Next() {
		var c ChunkResult
		if err := rows.Scan(&c.ID, &c.Title, &c.Content, &c.Score); err != nil {
			return nil, err
		}
		if c.Score > 0.3 {
			out = append(out, c)
		}
	}
	return out, rows.Err()
}

func (s *Service) keywordSearch(ctx context.Context, tenantID uuid.UUID, query string, limit int) ([]ChunkResult, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT dc.id, COALESCE(d.title,''), dc.content, 0.5
		FROM document_chunks dc
		JOIN documents d ON d.id = dc.document_id
		WHERE dc.tenant_id = $1 AND dc.content ILIKE $2
		LIMIT $3
	`, tenantID, "%"+query+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChunkResult
	for rows.Next() {
		var c ChunkResult
		if err := rows.Scan(&c.ID, &c.Title, &c.Content, &c.Score); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func chunkText(text string, size, overlap int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{text}
	}
	var chunks []string
	for i := 0; i < len(words); i += size - overlap {
		end := i + size
		if end > len(words) {
			end = len(words)
		}
		chunks = append(chunks, strings.Join(words[i:end], " "))
		if end == len(words) {
			break
		}
	}
	return chunks
}

func (s *Service) CreateDocument(ctx context.Context, tenantID uuid.UUID, title, filePath, mime string, tags []string) (uuid.UUID, error) {
	id := uuid.New()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO documents(id, tenant_id, title, file_path, mime_type, tags)
		VALUES($1,$2,$3,$4,$5,$6)
	`, id, tenantID, title, filePath, mime, tags)
	return id, err
}

func IndexGlossary(ctx context.Context, svc *Service, tenantID uuid.UUID, entries []GlossaryEntry) error {
	for _, e := range entries {
		docID, err := svc.CreateDocument(ctx, tenantID, e.Title, "glossary://"+e.Title, "text/plain", []string{e.Module, "glossary"})
		if err != nil {
			return err
		}
		content := fmt.Sprintf("%s: %s", e.Title, e.Content)
		if err := svc.IndexDocument(ctx, tenantID, docID, e.Title, content); err != nil {
			return err
		}
	}
	return nil
}

type GlossaryEntry struct {
	Title   string
	Content string
	Module  string
}
