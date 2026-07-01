package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Piuliss/erp-chat/internal/catalog"
	"github.com/Piuliss/erp-chat/internal/datasource"
	"github.com/Piuliss/erp-chat/internal/integrations/lumi"
	"github.com/Piuliss/erp-chat/internal/llm"
	"github.com/Piuliss/erp-chat/internal/nlengine"
	"github.com/Piuliss/erp-chat/internal/rag"
	"github.com/Piuliss/erp-chat/internal/sqlguard"
)

type PageContext struct {
	URL      string                 `json:"url"`
	Title    string                 `json:"title"`
	Entities map[string]interface{} `json:"entities,omitempty"`
}

type ERPContext struct {
	Source      string                 `json:"source"`
	TenantSlug  string                 `json:"tenant_slug"`
	Module      string                 `json:"module"`
	Entity      map[string]interface{} `json:"entity,omitempty"`
	Permissions []string               `json:"permissions,omitempty"`
}

type MessageRequest struct {
	Content     string       `json:"content"`
	PageContext *PageContext `json:"pageContext,omitempty"`
	ERPContext  *ERPContext  `json:"erpContext,omitempty"`
}

type ChatResponse struct {
	MessageID     uuid.UUID  `json:"message_id"`
	Route         string     `json:"route"`
	AnswerText    string     `json:"answer_text"`
	SQL           *SQLInfo   `json:"sql,omitempty"`
	Data          *QueryData `json:"data,omitempty"`
	Visualization *VizSpec   `json:"visualization,omitempty"`
	Sources       []Source   `json:"sources,omitempty"`
	Confidence    float64    `json:"confidence"`
}

type SQLInfo struct {
	Generated      string `json:"generated"`
	Validated      bool   `json:"validated"`
	ExplainSummary string `json:"explain_summary,omitempty"`
}

type QueryData struct {
	Columns  []string        `json:"columns"`
	Rows     [][]interface{} `json:"rows"`
	RowCount int             `json:"row_count"`
}

type VizSpec struct {
	Type string                 `json:"type"`
	Spec map[string]interface{} `json:"spec,omitempty"`
}

type Source struct {
	Type    string `json:"type"`
	Title   string `json:"title"`
	ChunkID string `json:"chunk_id,omitempty"`
}

type Service struct {
	pool     *pgxpool.Pool
	llm      *llm.Registry
	catalog  *catalog.Service
	rag      *rag.Service
	nlEngine *nlengine.Client
	provider string
}

func NewService(pool *pgxpool.Pool, reg *llm.Registry, cat *catalog.Service, ragSvc *rag.Service, nl *nlengine.Client, provider string) *Service {
	return &Service{pool: pool, llm: reg, catalog: cat, rag: ragSvc, nlEngine: nl, provider: provider}
}

func (s *Service) CreateSession(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID) (uuid.UUID, error) {
	id := uuid.New()
	_, err := s.pool.Exec(ctx, `INSERT INTO chat_sessions(id, tenant_id, user_id) VALUES($1,$2,$3)`, id, tenantID, userID)
	return id, err
}

func (s *Service) ProcessMessage(ctx context.Context, tenantID, sessionID uuid.UUID, req MessageRequest, encKey string) (ChatResponse, error) {
	route := classifyIntent(req.Content)
	msgID := uuid.New()
	history := s.loadSessionHistory(ctx, sessionID, 10)

	module := ""
	var perms []string
	if req.ERPContext != nil {
		module = req.ERPContext.Module
		perms = req.ERPContext.Permissions
	}
	allowed := lumi.ResolveAllowedTables(perms)

	switch route {
	case "rag":
		resp, err := s.handleRAG(ctx, tenantID, req)
		if err != nil {
			return ChatResponse{}, err
		}
		resp.MessageID = msgID
		s.persist(ctx, sessionID, tenantID, req.Content, resp)
		return resp, nil
	case "hybrid":
		resp, err := s.handleHybrid(ctx, tenantID, req, module, encKey, allowed, msgID, history)
		if err != nil {
			return ChatResponse{}, err
		}
		s.persist(ctx, sessionID, tenantID, req.Content, resp)
		return resp, nil
	case "sql":
		if metric, err := s.catalog.MatchMetric(ctx, tenantID, req.Content); err == nil && metric != nil {
			resp, err := s.executeMetric(ctx, tenantID, req, metric, encKey, msgID)
			if err != nil {
				return ChatResponse{}, err
			}
			s.persist(ctx, sessionID, tenantID, req.Content, resp)
			return resp, nil
		}
		resp, err := s.handleSQL(ctx, tenantID, req, module, encKey, allowed, msgID, history)
		if err != nil {
			return ChatResponse{}, err
		}
		resp.MessageID = msgID
		s.persist(ctx, sessionID, tenantID, req.Content, resp)
		return resp, nil
	default:
		resp := ChatResponse{
			MessageID:  msgID,
			Route:      "clarify",
			AnswerText: "¿Podrías precisar si te refieres a métricas de ventas, stock, caja o documentación de políticas?",
			Confidence: 0.4,
		}
		s.persist(ctx, sessionID, tenantID, req.Content, resp)
		return resp, nil
	}
}

func classifyIntent(content string) string {
	lower := strings.ToLower(content)
	docWords := []string{"política", "policy", "documento", "procedimiento", "qué dice", "definición", "significa", "cómo se calcula"}
	for _, w := range docWords {
		if strings.Contains(lower, w) {
			if strings.Contains(lower, "cuánt") || strings.Contains(lower, "total") || strings.Contains(lower, "suma") {
				return "hybrid"
			}
			return "rag"
		}
	}
	sqlWords := []string{"cuánt", "total", "venta", "stock", "caja", "kpi", "suma", "promedio", "mes", "día", "top", "ranking"}
	for _, w := range sqlWords {
		if strings.Contains(lower, w) {
			return "sql"
		}
	}
	return "clarify"
}

func (s *Service) loadSessionHistory(ctx context.Context, sessionID uuid.UUID, limit int) []llm.Message {
	rows, err := s.pool.Query(ctx, `
		SELECT role, content FROM chat_messages
		WHERE session_id=$1 ORDER BY created_at DESC LIMIT $2
	`, sessionID, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var msgs []llm.Message
	for rows.Next() {
		var role, content string
		if err := rows.Scan(&role, &content); err != nil {
			continue
		}
		msgs = append(msgs, llm.Message{Role: role, Content: content})
	}
	// reverse to chronological order
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs
}

func historyToNL(msgs []llm.Message) []nlengine.HistoryMessage {
	out := make([]nlengine.HistoryMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, nlengine.HistoryMessage{Role: m.Role, Content: m.Content})
	}
	return out
}

func formatHistoryBlock(msgs []llm.Message) string {
	if len(msgs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Recent conversation:\n")
	for _, m := range msgs {
		b.WriteString(fmt.Sprintf("%s: %s\n", m.Role, m.Content))
	}
	return b.String()
}

func (s *Service) handleHybrid(ctx context.Context, tenantID uuid.UUID, req MessageRequest, module, encKey string, allowed map[string]bool, msgID uuid.UUID, history []llm.Message) (ChatResponse, error) {
	ragResp, _ := s.handleRAG(ctx, tenantID, req)
	ragContext := ""
	if len(ragResp.Sources) > 0 {
		ragContext = ragResp.AnswerText
	}
	enriched := req
	if ragContext != "" {
		enriched.Content = fmt.Sprintf("%s\n\nContexto documental:\n%s", req.Content, ragContext)
	}
	sqlResp, err := s.handleSQL(ctx, tenantID, enriched, module, encKey, allowed, msgID, history)
	if err != nil {
		return ChatResponse{}, err
	}
	sqlResp.Route = "hybrid"
	sqlResp.MessageID = msgID
	if ragContext != "" {
		sqlResp.AnswerText = ragContext + "\n\n---\n\n" + sqlResp.AnswerText
	}
	if len(ragResp.Sources) > 0 {
		sqlResp.Sources = ragResp.Sources
	}
	return sqlResp, nil
}

func (s *Service) executeMetric(ctx context.Context, tenantID uuid.UUID, req MessageRequest, metric *catalog.Metric, encKey string, msgID uuid.UUID) (ChatResponse, error) {
	cfg, err := s.primaryDataSource(ctx, tenantID, encKey)
	if err != nil {
		return ChatResponse{MessageID: msgID, Route: "sql", AnswerText: "No hay fuente de datos configurada."}, nil
	}
	driver, err := datasource.OpenDriver(ctx, cfg)
	if err != nil {
		return ChatResponse{}, err
	}
	if closer, ok := driver.(interface{ Close() }); ok {
		defer closer.Close()
	}
	vr := sqlguard.ValidateReadOnly(metric.SQLTemplate, schemaAllow(cfg.SchemaAllowlist), 1000)
	if !vr.Valid {
		return ChatResponse{MessageID: msgID, Route: "sql", AnswerText: "KPI rechazado: " + vr.Reason}, nil
	}
	start := time.Now()
	result, err := driver.ExecuteReadQuery(ctx, vr.SQL)
	latency := int(time.Since(start).Milliseconds())
	if err != nil {
		return ChatResponse{MessageID: msgID, Route: "sql", AnswerText: fmt.Sprintf("Error KPI: %v", err)}, nil
	}
	LogQuery(ctx, s.pool, tenantID, msgID, "sql", vr.SQL, latency, result.RowCount, "kpi:"+metric.Name)
	viz := InferVisualization(result.Columns, result.Rows)
	return ChatResponse{
		MessageID:  msgID,
		Route:      "sql",
		AnswerText: fmt.Sprintf("%s: consulta ejecutada (%d filas).", metric.Description, result.RowCount),
		SQL:        &SQLInfo{Generated: vr.SQL, Validated: true, ExplainSummary: fmt.Sprintf("%d rows in %dms", result.RowCount, latency)},
		Data:       &QueryData{Columns: result.Columns, Rows: result.Rows, RowCount: result.RowCount},
		Visualization: viz,
		Confidence: 0.9,
	}, nil
}

func schemaAllow(list []string) map[string]bool {
	m := map[string]bool{"public": true, "lumi_analytics": true, "datalayer": true}
	for _, s := range list {
		m[s] = true
	}
	return m
}

func (s *Service) handleSQL(ctx context.Context, tenantID uuid.UUID, req MessageRequest, module, encKey string, allowed map[string]bool, msgID uuid.UUID, history []llm.Message) (ChatResponse, error) {
	if s.nlEngine != nil && s.nlEngine.Enabled() {
		if resp, ok, err := s.handleSQLViaNLEngine(ctx, tenantID, req, module, encKey, allowed, msgID, history); ok {
			return resp, err
		}
	}
	return s.handleSQLGo(ctx, tenantID, req, module, encKey, allowed, msgID, history)
}

func (s *Service) schemaContext(ctx context.Context, tenantID uuid.UUID, module, question string, limit int, allowed map[string]bool) (string, error) {
	if s.llm != nil {
		return s.catalog.BuildSchemaContextVector(ctx, tenantID, module, question, limit, s.llm, s.provider, allowed)
	}
	return s.catalog.BuildSchemaContext(ctx, tenantID, module, limit, allowed)
}

func (s *Service) handleSQLGo(ctx context.Context, tenantID uuid.UUID, req MessageRequest, module, encKey string, allowed map[string]bool, msgID uuid.UUID, history []llm.Message) (ChatResponse, error) {
	schemaCtx, err := s.schemaContext(ctx, tenantID, module, req.Content, 8, allowed)
	if err != nil {
		return ChatResponse{}, err
	}
	entityHint := ""
	if req.ERPContext != nil && req.ERPContext.Entity != nil {
		b, _ := json.Marshal(req.ERPContext.Entity)
		entityHint = string(b)
	}
	historyBlock := formatHistoryBlock(history)
	prompt := fmt.Sprintf(`%sGenerate a PostgreSQL SELECT query only. Schema context:
%s
User question: %s
Entity context: %s
Rules: read-only SELECT, include LIMIT 1000, use approved views when available.`, historyBlock, schemaCtx, req.Content, entityHint)

	messages := []llm.Message{
		{Role: "system", Content: "You are a SQL expert. Return ONLY the SQL query, no markdown."},
	}
	for _, h := range history {
		messages = append(messages, h)
	}
	messages = append(messages, llm.Message{Role: "user", Content: prompt})

	comp, err := s.llm.Complete(ctx, s.provider, llm.CompletionRequest{
		Messages:    messages,
		Temperature: 0.1,
	})
	if err != nil {
		return ChatResponse{Route: "sql", AnswerText: "No pude generar SQL: " + err.Error()}, nil
	}

	sqlText := cleanSQL(comp.Content)
	vr := sqlguard.ValidateReadOnly(sqlText, schemaAllow(nil), 1000)
	if !vr.Valid {
		return ChatResponse{
			Route:      "sql",
			AnswerText: fmt.Sprintf("Consulta rechazada por seguridad: %s", vr.Reason),
			SQL:        &SQLInfo{Generated: sqlText, Validated: false},
		}, nil
	}
	return s.runSQL(ctx, tenantID, req, vr.SQL, encKey, msgID, s.provider, schemaCtx, entityHint, history)
}

func (s *Service) handleSQLViaNLEngine(ctx context.Context, tenantID uuid.UUID, req MessageRequest, module, encKey string, allowed map[string]bool, msgID uuid.UUID, history []llm.Message) (ChatResponse, bool, error) {
	schemaCtx, err := s.schemaContext(ctx, tenantID, module, req.Content, 12, allowed)
	if err != nil {
		return ChatResponse{}, false, nil
	}
	dsCfg, err := s.primaryDataSource(ctx, tenantID, encKey)
	if err != nil {
		return ChatResponse{}, false, nil
	}
	pass, err := dsCfg.Password()
	if err != nil {
		return ChatResponse{}, false, nil
	}
	var erpRaw json.RawMessage
	if req.ERPContext != nil {
		erpRaw, _ = json.Marshal(req.ERPContext)
	}
	nlResp, err := s.nlEngine.Ask(ctx, nlengine.AskRequest{
		TenantID:            tenantID.String(),
		Question:            req.Content,
		Module:              module,
		SchemaContext:       schemaCtx,
		ERPContext:          erpRaw,
		ConversationHistory: historyToNL(history),
		Connection: &nlengine.Connection{
			Type:            dsCfg.Type,
			Host:            dsCfg.Host,
			Port:            dsCfg.Port,
			DatabaseName:    dsCfg.DatabaseName,
			Username:        dsCfg.Username,
			Password:        pass,
			SSLMode:         dsCfg.SSLMode,
			SchemaAllowlist: dsCfg.SchemaAllowlist,
		},
	})
	if err != nil {
		return ChatResponse{}, false, nil
	}
	out := ChatResponse{
		Route:      nlResp.Route,
		AnswerText: nlResp.AnswerText,
		Confidence: nlResp.Confidence,
	}
	if nlResp.SQL != nil {
		out.SQL = &SQLInfo{
			Generated:      nlResp.SQL.Generated,
			Validated:      nlResp.SQL.Validated,
			ExplainSummary: nlResp.SQL.ExplainSummary,
		}
		latency := parseLatencySummary(nlResp.SQL.ExplainSummary)
		rowCount := 0
		if nlResp.Data != nil {
			rowCount = nlResp.Data.RowCount
		}
		LogQuery(ctx, s.pool, tenantID, msgID, nlResp.Route, nlResp.SQL.Generated, latency, rowCount, "nl-engine")
	}
	if nlResp.Data != nil {
		out.Data = &QueryData{Columns: nlResp.Data.Columns, Rows: nlResp.Data.Rows, RowCount: nlResp.Data.RowCount}
		out.Visualization = InferVisualization(nlResp.Data.Columns, nlResp.Data.Rows)
	} else {
		out.Visualization = &VizSpec{Type: "table"}
	}
	return out, true, nil
}

func (s *Service) runSQL(ctx context.Context, tenantID uuid.UUID, req MessageRequest, sqlText, encKey string, msgID uuid.UUID, provider, schemaCtx, entityHint string, history []llm.Message) (ChatResponse, error) {
	cfg, err := s.primaryDataSource(ctx, tenantID, encKey)
	if err != nil {
		return ChatResponse{Route: "sql", AnswerText: "No hay fuente de datos configurada.", SQL: &SQLInfo{Generated: sqlText, Validated: true}}, nil
	}
	driver, err := datasource.OpenDriver(ctx, cfg)
	if err != nil {
		return ChatResponse{}, err
	}
	if closer, ok := driver.(interface{ Close() }); ok {
		defer closer.Close()
	}

	const maxRetries = 2
	currentSQL := sqlText
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		start := time.Now()
		result, err := driver.ExecuteReadQuery(ctx, currentSQL)
		latency := int(time.Since(start).Milliseconds())
		if err == nil {
			LogQuery(ctx, s.pool, tenantID, msgID, "sql", currentSQL, latency, result.RowCount, provider)
			summaryMsgs := []llm.Message{}
			for _, h := range history {
				summaryMsgs = append(summaryMsgs, h)
			}
			summaryMsgs = append(summaryMsgs, llm.Message{
				Role:    "user",
				Content: fmt.Sprintf("Summarize in Spanish for business user. Question: %s. Rows: %d. Columns: %v", req.Content, result.RowCount, result.Columns),
			})
			summary, _ := s.llm.Complete(ctx, s.provider, llm.CompletionRequest{
				Messages:    summaryMsgs,
				Temperature: 0.3,
			})
			return ChatResponse{
				Route:         "sql",
				AnswerText:    summary.Content,
				SQL:           &SQLInfo{Generated: currentSQL, Validated: true, ExplainSummary: fmt.Sprintf("%d rows in %dms", result.RowCount, latency)},
				Data:          &QueryData{Columns: result.Columns, Rows: result.Rows, RowCount: result.RowCount},
				Visualization: InferVisualization(result.Columns, result.Rows),
				Confidence:    0.85,
			}, nil
		}
		lastErr = err
		if attempt >= maxRetries {
			break
		}
		retryPrompt := fmt.Sprintf(`%sThe previous SQL failed. Fix it.

Failed SQL:
%s

PostgreSQL error:
%v

Schema context:
%s
User question: %s
Entity context: %s
Return ONLY the corrected SQL query.`, formatHistoryBlock(history), currentSQL, err, schemaCtx, req.Content, entityHint)
		comp, compErr := s.llm.Complete(ctx, s.provider, llm.CompletionRequest{
			Messages: []llm.Message{
				{Role: "system", Content: "You are a SQL expert. Return ONLY the SQL query, no markdown."},
				{Role: "user", Content: retryPrompt},
			},
			Temperature: 0.1,
		})
		if compErr != nil {
			break
		}
		retrySQL := cleanSQL(comp.Content)
		vr := sqlguard.ValidateReadOnly(retrySQL, schemaAllow(nil), 1000)
		if !vr.Valid {
			break
		}
		currentSQL = vr.SQL
	}
	return ChatResponse{Route: "sql", AnswerText: fmt.Sprintf("Error ejecutando SQL: %v", lastErr), SQL: &SQLInfo{Generated: currentSQL, Validated: true}}, nil
}

func cleanSQL(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```sql")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func (s *Service) handleRAG(ctx context.Context, tenantID uuid.UUID, req MessageRequest) (ChatResponse, error) {
	chunks, err := s.rag.Search(ctx, tenantID, req.Content, 5)
	if err != nil || len(chunks) == 0 {
		return ChatResponse{Route: "rag", AnswerText: "No encontré información relevante en los documentos indexados.", Confidence: 0.3}, nil
	}
	var ctxText string
	var sources []Source
	for _, c := range chunks {
		ctxText += c.Content + "\n---\n"
		sources = append(sources, Source{Type: "document", Title: c.Title, ChunkID: c.ID.String()})
	}
	comp, err := s.llm.Complete(ctx, s.provider, llm.CompletionRequest{
		Messages: []llm.Message{
			{Role: "system", Content: "Answer in Spanish using ONLY the provided context. Cite sources."},
			{Role: "user", Content: fmt.Sprintf("Context:\n%s\n\nQuestion: %s", ctxText, req.Content)},
		},
		Temperature: 0.3,
	})
	if err != nil {
		return ChatResponse{}, err
	}
	return ChatResponse{Route: "rag", AnswerText: comp.Content, Sources: sources, Confidence: 0.8}, nil
}

func (s *Service) primaryDataSource(ctx context.Context, tenantID uuid.UUID, encKey string) (datasource.SourceConfig, error) {
	var cfg datasource.SourceConfig
	cfg.EncryptionKey = encKey
	err := s.pool.QueryRow(ctx, `
		SELECT type, host, port, database_name, username, password_encrypted, ssl_mode, schema_allowlist, connector_config
		FROM data_sources WHERE tenant_id=$1 AND is_active=true ORDER BY created_at LIMIT 1
	`, tenantID).Scan(&cfg.Type, &cfg.Host, &cfg.Port, &cfg.DatabaseName, &cfg.Username, &cfg.PasswordStored, &cfg.SSLMode, &cfg.SchemaAllowlist, &cfg.ConnectorConfig)
	return cfg, err
}

func (s *Service) persist(ctx context.Context, sessionID, tenantID uuid.UUID, content string, resp ChatResponse) {
	b, _ := json.Marshal(resp)
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO chat_messages(id, session_id, tenant_id, role, content, route, response)
		VALUES($1,$2,$3,'assistant',$4,$5,$6)
	`, resp.MessageID, sessionID, tenantID, resp.AnswerText, resp.Route, b)
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO chat_messages(session_id, tenant_id, role, content)
		VALUES($1,$2,'user',$3)
	`, sessionID, tenantID, content)
}
