package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Piuliss/erp-chat/internal/apikeys"
	"github.com/Piuliss/erp-chat/internal/auth"
	"github.com/Piuliss/erp-chat/internal/catalog"
	"github.com/Piuliss/erp-chat/internal/chat"
	"github.com/Piuliss/erp-chat/internal/connectors"
	"github.com/Piuliss/erp-chat/internal/datasource"
	"github.com/Piuliss/erp-chat/internal/integrations/lumi"
	"github.com/Piuliss/erp-chat/internal/jobs"
	"github.com/Piuliss/erp-chat/internal/llm"
	"github.com/Piuliss/erp-chat/internal/nlengine"
	"github.com/Piuliss/erp-chat/internal/observability"
	"github.com/Piuliss/erp-chat/internal/rag"
	"github.com/Piuliss/erp-chat/internal/ratelimit"
	"github.com/Piuliss/erp-chat/internal/savedcharts"
	"github.com/Piuliss/erp-chat/internal/security"
	"github.com/Piuliss/erp-chat/internal/setup"
	"github.com/Piuliss/erp-chat/internal/widget"
)

type Deps struct {
	Pool       *pgxpool.Pool
	Tenants    *TenantStore
	Sources    *DataSourceStore
	Catalog    *catalog.Service
	Chat       *chat.Service
	Setup      *setup.Service
	Golden     *setup.GoldenService
	Widget     *widget.Service
	RAG        *rag.Service
	SavedCharts *savedcharts.Service
	Lumi       *lumi.IntegrationService
	APIKeys    *apikeys.Service
	NLEngine   *nlengine.Client
	Jobs       *jobs.Processor
	ConnReg    *connectors.Registry
	LLMReg     *llm.Registry
	DefaultLLM string
	DevBypass  bool
	EncKey     string
	Limiter    *ratelimit.Limiter
	WidgetApp  string
	RateChat   int
	RateWidget int
	LumiKey    string
}

type TenantDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type DataSourceInput struct {
	Name          string                 `json:"name"`
	Type          string                 `json:"type"`
	ConnectorType string                 `json:"connector_type"`
	Host          string                 `json:"host"`
	Port          int                    `json:"port"`
	DatabaseName  string                 `json:"database_name"`
	Username      string                 `json:"username"`
	Password      string                 `json:"password"`
	SSLMode       string                 `json:"ssl_mode"`
	SchemaList    []string               `json:"schema_allowlist"`
	ConnectorCfg  map[string]interface{} `json:"connector_config"`
}

type DataSourceDTO struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	ConnectorType string    `json:"connector_type"`
	Host          string    `json:"host"`
	Port          int       `json:"port"`
	DatabaseName  string    `json:"database_name"`
	Username      string    `json:"username"`
	IsActive      bool      `json:"is_active"`
}

type TenantStore struct{ pool *pgxpool.Pool }

func NewTenantStore(pool *pgxpool.Pool) *TenantStore { return &TenantStore{pool: pool} }

func (s *TenantStore) Create(ctx context.Context, name, slug string) (uuid.UUID, error) {
	id := uuid.New()
	_, err := s.pool.Exec(ctx, `INSERT INTO tenants(id,name,slug) VALUES($1,$2,$3)`, id, name, slug)
	return id, err
}

func (s *TenantStore) List(ctx context.Context) ([]TenantDTO, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,name,slug FROM tenants ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TenantDTO
	for rows.Next() {
		var t TenantDTO
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *TenantStore) GetBySlug(ctx context.Context, slug string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `SELECT id FROM tenants WHERE slug=$1`, slug).Scan(&id)
	return id, err
}

type DataSourceStore struct {
	pool   *pgxpool.Pool
	encKey string
}

func NewDataSourceStore(pool *pgxpool.Pool, encKey string) *DataSourceStore {
	return &DataSourceStore{pool: pool, encKey: encKey}
}

func (s *DataSourceStore) Create(ctx context.Context, tenantID uuid.UUID, in DataSourceInput) (uuid.UUID, error) {
	id := uuid.New()
	if in.ConnectorType == "" {
		in.ConnectorType = "generic_pg"
	}
	if in.Type == "" {
		in.Type = "direct"
	}
	if in.SSLMode == "" {
		in.SSLMode = "disable"
	}
	if in.Port == 0 {
		in.Port = 5432
	}
	encPass, err := security.EncryptSecret(s.encKey, in.Password)
	if err != nil {
		return uuid.Nil, err
	}
	cfgJSON, _ := json.Marshal(in.ConnectorCfg)
	_, err = s.pool.Exec(ctx, `
		INSERT INTO data_sources(id,tenant_id,name,type,connector_type,host,port,database_name,username,password_encrypted,ssl_mode,schema_allowlist,connector_config)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`, id, tenantID, in.Name, in.Type, in.ConnectorType, in.Host, in.Port, in.DatabaseName, in.Username, encPass, in.SSLMode, in.SchemaList, cfgJSON)
	return id, err
}

func (s *DataSourceStore) List(ctx context.Context, tenantID uuid.UUID) ([]DataSourceDTO, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id,name,connector_type,host,port,database_name,username,is_active
		FROM data_sources WHERE tenant_id=$1 ORDER BY created_at
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DataSourceDTO
	for rows.Next() {
		var d DataSourceDTO
		if err := rows.Scan(&d.ID, &d.Name, &d.ConnectorType, &d.Host, &d.Port, &d.DatabaseName, &d.Username, &d.IsActive); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *DataSourceStore) Get(ctx context.Context, tenantID, id uuid.UUID) (DataSourceDTO, error) {
	var d DataSourceDTO
	err := s.pool.QueryRow(ctx, `
		SELECT id,name,connector_type,host,port,database_name,username,is_active
		FROM data_sources WHERE id=$1 AND tenant_id=$2
	`, id, tenantID).Scan(&d.ID, &d.Name, &d.ConnectorType, &d.Host, &d.Port, &d.DatabaseName, &d.Username, &d.IsActive)
	return d, err
}

func (s *DataSourceStore) Update(ctx context.Context, tenantID, id uuid.UUID, in DataSourceInput) error {
	if in.ConnectorType == "" {
		in.ConnectorType = "generic_pg"
	}
	if in.Type == "" {
		in.Type = "direct"
	}
	if in.SSLMode == "" {
		in.SSLMode = "disable"
	}
	if in.Port == 0 {
		in.Port = 5432
	}
	cfgJSON, _ := json.Marshal(in.ConnectorCfg)
	if in.Password != "" {
		encPass, err := security.EncryptSecret(s.encKey, in.Password)
		if err != nil {
			return err
		}
		_, err = s.pool.Exec(ctx, `
			UPDATE data_sources SET name=$1, type=$2, connector_type=$3, host=$4, port=$5,
			       database_name=$6, username=$7, password_encrypted=$8, ssl_mode=$9,
			       schema_allowlist=$10, connector_config=$11, updated_at=NOW()
			WHERE id=$12 AND tenant_id=$13
		`, in.Name, in.Type, in.ConnectorType, in.Host, in.Port, in.DatabaseName, in.Username, encPass, in.SSLMode, in.SchemaList, cfgJSON, id, tenantID)
		return err
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE data_sources SET name=$1, type=$2, connector_type=$3, host=$4, port=$5,
		       database_name=$6, username=$7, ssl_mode=$8, schema_allowlist=$9,
		       connector_config=$10, updated_at=NOW()
		WHERE id=$11 AND tenant_id=$12
	`, in.Name, in.Type, in.ConnectorType, in.Host, in.Port, in.DatabaseName, in.Username, in.SSLMode, in.SchemaList, cfgJSON, id, tenantID)
	return err
}

func (s *DataSourceStore) sourceConfig(ctx context.Context, tenantID, id uuid.UUID) (datasource.SourceConfig, error) {
	var cfg datasource.SourceConfig
	cfg.EncryptionKey = s.encKey
	err := s.pool.QueryRow(ctx, `
		SELECT type, host, port, database_name, username, password_encrypted, ssl_mode, schema_allowlist, connector_config
		FROM data_sources WHERE id=$1 AND tenant_id=$2
	`, id, tenantID).Scan(&cfg.Type, &cfg.Host, &cfg.Port, &cfg.DatabaseName, &cfg.Username, &cfg.PasswordStored, &cfg.SSLMode, &cfg.SchemaAllowlist, &cfg.ConnectorConfig)
	return cfg, err
}

func (s *DataSourceStore) Test(ctx context.Context, tenantID, id uuid.UUID) error {
	cfg, err := s.sourceConfig(ctx, tenantID, id)
	if err != nil {
		return err
	}
	driver, err := datasource.OpenDriver(ctx, cfg)
	if err != nil {
		return err
	}
	if closer, ok := driver.(interface{ Close() }); ok {
		defer closer.Close()
	}
	return driver.TestConnection(ctx)
}

func joinSchemas(schemas []string) string {
	if len(schemas) == 0 {
		return ""
	}
	out := schemas[0]
	for _, s := range schemas[1:] {
		out += "," + s
	}
	return out
}

func (d *Deps) enqueueCatalogEmbed(ctx context.Context, tenantID uuid.UUID) {
	if d.Jobs == nil {
		return
	}
	_ = d.Jobs.Enqueue(ctx, tenantID, "catalog.embed", map[string]interface{}{"tenant_id": tenantID})
}

func (d *Deps) seedLumiMetrics(ctx context.Context, tenantID uuid.UUID) {
	if d.ConnReg == nil {
		return
	}
	c := d.ConnReg.Get("lumi")
	if c == nil {
		return
	}
	_, _ = d.Catalog.SeedMetrics(ctx, tenantID, c.DefaultMetrics())
}

func (d *Deps) syncNLEngineCatalog(ctx context.Context, tenantID uuid.UUID, glossary []map[string]interface{}) {
	if d.NLEngine == nil || !d.NLEngine.Enabled() {
		return
	}
	ents, err := d.Catalog.ExportEntityMaps(ctx, tenantID)
	if err != nil {
		return
	}
	_ = d.NLEngine.SyncContext(ctx, nlengine.ContextPayload{
		TenantID: tenantID.String(),
		Entities: ents,
		Glossary: glossary,
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func tenantIDFrom(r *http.Request) (uuid.UUID, error) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(claims.TenantID)
}

func (d *Deps) resolveTenantID(r *http.Request) (uuid.UUID, error) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		return uuid.Nil, err
	}
	if id, err := uuid.Parse(claims.TenantID); err == nil {
		return id, nil
	}
	if d.Tenants != nil {
		return d.Tenants.GetBySlug(r.Context(), claims.TenantID)
	}
	return uuid.Nil, fmt.Errorf("invalid tenant id")
}

func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (d *Deps) CreateTenant(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	id, err := d.Tenants.Create(r.Context(), in.Name, in.Slug)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{"id": id})
}

func (d *Deps) ListTenants(w http.ResponseWriter, r *http.Request) {
	list, err := d.Tenants.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (d *Deps) Me(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, claims)
}

func (d *Deps) ListChatMessages(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	sid, _ := uuid.Parse(chi.URLParam(r, "id"))
	rows, err := d.Pool.Query(r.Context(), `
		SELECT id, role, content, route, response, created_at
		FROM chat_messages WHERE session_id=$1 AND tenant_id=$2 ORDER BY created_at
	`, sid, tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type msg struct {
		ID        uuid.UUID       `json:"id"`
		Role      string          `json:"role"`
		Content   string          `json:"content"`
		Route     *string         `json:"route,omitempty"`
		Response  json.RawMessage `json:"response,omitempty"`
		CreatedAt string          `json:"created_at"`
	}
	var list []msg
	for rows.Next() {
		var m msg
		var created interface{}
		if err := rows.Scan(&m.ID, &m.Role, &m.Content, &m.Route, &m.Response, &created); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		m.CreatedAt = fmt.Sprint(created)
		list = append(list, m)
	}
	writeJSON(w, http.StatusOK, list)
}

func (d *Deps) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email      string `json:"email"`
		TenantID   string `json:"tenant_id"`
		TenantSlug string `json:"tenant_slug"`
		Role       string `json:"role"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	tid := in.TenantID
	if tid == "" && in.TenantSlug != "" {
		id, err := d.Tenants.GetBySlug(r.Context(), in.TenantSlug)
		if err != nil {
			http.Error(w, `{"error":"tenant not found"}`, http.StatusBadRequest)
			return
		}
		tid = id.String()
	}
	if tid == "" {
		http.Error(w, `{"error":"tenant_id or tenant_slug required"}`, http.StatusBadRequest)
		return
	}
	secret, _ := r.Context().Value("jwt_secret").(string)
	issuer, _ := r.Context().Value("jwt_issuer").(string)
	token, err := auth.IssueToken(secret, issuer, auth.Claims{
		TenantID: tid,
		Role:     in.Role,
		Email:    in.Email,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"access_token": token,
		"tenant_id":    tid,
	})
}

func (d *Deps) CreateDataSource(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var in DataSourceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	id, err := d.Sources.Create(r.Context(), tid, in)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	st, _ := d.Setup.GetStatus(r.Context(), tid)
	st.CurrentStep = "connector"
	if step, ok := st.Steps["connect"]; ok {
		step.Done = true
		step.DataSourceID = &id
		st.Steps["connect"] = step
	}
	_ = d.Setup.SaveStatus(r.Context(), tid, st)
	writeJSON(w, http.StatusCreated, map[string]interface{}{"id": id})
}

func (d *Deps) ListDataSources(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	list, err := d.Sources.List(r.Context(), tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (d *Deps) TestDataSource(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id, _ := uuid.Parse(chi.URLParam(r, "id"))
	if err := d.Sources.Test(r.Context(), tid, id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
}

func (d *Deps) TestConnectionInline(w http.ResponseWriter, r *http.Request) {
	var in DataSourceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if in.Port == 0 {
		in.Port = 5432
	}
	if in.Type == "" {
		in.Type = "direct"
	}
	cfg := datasource.SourceConfig{
		Type:            in.Type,
		Host:            in.Host,
		Port:            in.Port,
		DatabaseName:    in.DatabaseName,
		Username:        in.Username,
		PasswordStored:  "plain:" + in.Password,
		SSLMode:         in.SSLMode,
		SchemaAllowlist: in.SchemaList,
		EncryptionKey:   d.EncKey,
	}
	if in.ConnectorCfg != nil {
		cfg.ConnectorConfig, _ = json.Marshal(in.ConnectorCfg)
	}
	driver, err := datasource.OpenDriver(r.Context(), cfg)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	if closer, ok := driver.(interface{ Close() }); ok {
		defer closer.Close()
	}
	if err := driver.TestConnection(r.Context()); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
}

func (d *Deps) SyncCatalog(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	id, _ := uuid.Parse(chi.URLParam(r, "id"))
	n, err := d.Catalog.SyncFromDataSource(r.Context(), tid, id, d.EncKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	st, _ := d.Setup.GetStatus(r.Context(), tid)
	st.CurrentStep = "catalog_review"
	if step, ok := st.Steps["discovery"]; ok {
		step.Done = true
		st.Steps["discovery"] = step
	}
	_ = d.Setup.SaveStatus(r.Context(), tid, st)
	d.syncNLEngineCatalog(r.Context(), tid, nil)
	d.enqueueCatalogEmbed(r.Context(), tid)
	writeJSON(w, http.StatusOK, map[string]interface{}{"synced": n})
}

func (d *Deps) ListCatalogEntities(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	list, err := d.Catalog.ListEntities(r.Context(), tid, r.URL.Query().Get("status"), r.URL.Query().Get("module"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (d *Deps) GetCatalogEntity(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	eid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	entity, err := d.Catalog.GetEntity(r.Context(), tid, eid)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, entity)
}

func (d *Deps) UpdateCatalogEntity(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	eid, _ := uuid.Parse(chi.URLParam(r, "id"))
	var in struct {
		Description  string          `json:"description"`
		BusinessName string          `json:"business_name"`
		Module       string          `json:"module"`
		Status       string          `json:"status"`
		IsPII        bool            `json:"is_pii"`
		Columns      json.RawMessage `json:"columns"`
		Synonyms     []string        `json:"synonyms"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if in.Columns != nil || in.Module != "" || len(in.Synonyms) > 0 {
		if err := d.Catalog.UpdateEntityMapping(r.Context(), tid, eid, in.BusinessName, in.Description, in.Module, in.Columns, in.Synonyms); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if err := d.Catalog.UpdateEntity(r.Context(), tid, eid, in.Description, in.BusinessName, in.Status, in.IsPII); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (d *Deps) ApproveCatalogBatch(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var in struct {
		IDs []uuid.UUID `json:"ids"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	n, err := d.Catalog.ApproveBatch(r.Context(), tid, in.IDs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	approved, _ := d.Catalog.ApprovedCount(r.Context(), tid)
	st, _ := d.Setup.GetStatus(r.Context(), tid)
	if step, ok := st.Steps["catalog_review"]; ok {
		step.ApprovedCount = approved
		if approved >= step.MinRequired || approved >= 10 {
			step.Done = true
		}
		st.Steps["catalog_review"] = step
		_ = d.Setup.SaveStatus(r.Context(), tid, st)
	}
	d.enqueueCatalogEmbed(r.Context(), tid)
	writeJSON(w, http.StatusOK, map[string]int{"approved": n})
}

func (d *Deps) CreateChatSession(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	ok, _ := d.Setup.IsChatAllowed(r.Context(), tid)
	if !d.DevBypass && !ok {
		http.Error(w, `{"error":"SETUP_INCOMPLETE"}`, http.StatusForbidden)
		return
	}
	id, err := d.Chat.CreateSession(r.Context(), tid, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

func (d *Deps) SendChatMessage(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	ok, _ := d.Setup.IsChatAllowed(r.Context(), tid)
	if !d.DevBypass && !ok {
		http.Error(w, `{"error":"SETUP_INCOMPLETE"}`, http.StatusForbidden)
		return
	}
	if d.Limiter != nil {
		allowed, _ := d.Limiter.Allow(r.Context(), ratelimit.TenantChatKey(tid.String(), r.RemoteAddr), d.RateChat, time.Minute)
		if !allowed {
			http.Error(w, `{"error":"rate_limit_exceeded"}`, http.StatusTooManyRequests)
			return
		}
	}
	sid, _ := uuid.Parse(chi.URLParam(r, "id"))
	var req chat.MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	resp, err := d.Chat.ProcessMessage(r.Context(), tid, sid, req, d.EncKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	observability.RecordChatMessage(resp.Route, tid.String())
	writeJSON(w, http.StatusOK, resp)
}

func (d *Deps) SetupStatus(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	st, err := d.Setup.GetStatus(r.Context(), tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	approved, _ := d.Catalog.ApprovedCount(r.Context(), tid)
	if step, ok := st.Steps["catalog_review"]; ok {
		step.ApprovedCount = approved
		st.Steps["catalog_review"] = step
	}
	metrics, _ := d.Catalog.MetricsCount(r.Context(), tid)
	if step, ok := st.Steps["kpis"]; ok {
		if metrics > 0 {
			step.Done = true
		}
		st.Steps["kpis"] = step
	}
	if d.Golden != nil {
		score, _, _ := d.Golden.ScorePct(tid, "lumi")
		if step, ok := st.Steps["golden_test"]; ok && score > 0 {
			step.ScorePct = &score
			st.Steps["golden_test"] = step
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"onboarding": st, "next_route": setup.NextRoute(st)})
}

func (d *Deps) SetupUpdate(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var patch struct {
		CurrentStep string                    `json:"current_step"`
		Steps       map[string]setup.StepState `json:"steps"`
		Onboarding  *setup.OnboardingState    `json:"onboarding"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if patch.Onboarding != nil {
		if err := d.Setup.SaveStatus(r.Context(), tid, *patch.Onboarding); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		if err := d.Setup.PatchStatus(r.Context(), tid, patch.CurrentStep, patch.Steps); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (d *Deps) SetupComplete(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	st, err := d.Setup.GetStatus(r.Context(), tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	approved, _ := d.Catalog.ApprovedCount(r.Context(), tid)
	if step, ok := st.Steps["catalog_review"]; ok {
		step.ApprovedCount = approved
		st.Steps["catalog_review"] = step
	}
	metrics, _ := d.Catalog.MetricsCount(r.Context(), tid)
	if step, ok := st.Steps["kpis"]; ok {
		if metrics >= 1 {
			step.Done = true
		}
		st.Steps["kpis"] = step
	}
	_ = d.Setup.SaveStatus(r.Context(), tid, st)
	if err := d.Setup.CompleteSetup(r.Context(), tid); err != nil {
		if ge, ok := err.(setup.GateError); ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": ge.Error(), "step": ge.Step})
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"setup_complete": true})
}

func (d *Deps) WidgetBootstrap(w http.ResponseWriter, r *http.Request) {
	var in struct {
		WidgetID string `json:"widget_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = r.Header.Get("Referer")
	}
	if d.Limiter != nil && in.WidgetID != "" {
		allowed, _ := d.Limiter.Allow(r.Context(), ratelimit.WidgetChatKey(in.WidgetID, r.RemoteAddr), d.RateWidget, time.Minute)
		if !allowed {
			http.Error(w, `{"error":"rate_limit_exceeded"}`, http.StatusTooManyRequests)
			return
		}
	}
	token, tenantID, err := d.Widget.Bootstrap(r.Context(), in.WidgetID, origin)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusForbidden)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"token": token, "tenant_id": tenantID})
}

func (d *Deps) WidgetConfig(w http.ResponseWriter, r *http.Request) {
	widgetID := r.URL.Query().Get("widget_id")
	if widgetID == "" {
		http.Error(w, `{"error":"widget_id required"}`, http.StatusBadRequest)
		return
	}
	cfg, err := d.Widget.GetPublicConfig(r.Context(), widgetID, d.WidgetApp)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (d *Deps) CreateDocument(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var in struct {
		Title   string   `json:"title"`
		Content string   `json:"content"`
		Tags    []string `json:"tags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if in.Tags == nil {
		in.Tags = []string{}
	}
	docID, err := d.RAG.CreateDocument(r.Context(), tid, in.Title, "inline://"+in.Content, "text/plain", in.Tags)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := d.RAG.IndexDocument(r.Context(), tid, docID, in.Title, in.Content); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": docID})
}

func (d *Deps) LumiToken(w http.ResponseWriter, r *http.Request) {
	if !d.requireIntegrationScope(w, r, apikeys.ScopeIntegrationToken) {
		return
	}
	var req lumi.TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if _, ok := d.resolveIntegrationTenantSlug(w, r, req.LumiTenant); !ok {
		return
	}
	token, err := d.Lumi.IssueChatToken(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (d *Deps) LumiEvents(w http.ResponseWriter, r *http.Request) {
	if !d.requireIntegrationScope(w, r, apikeys.ScopeIntegrationEvents) {
		return
	}
	var ev struct {
		EventType string          `json:"event_type"`
		Payload   json.RawMessage `json:"payload"`
	}
	if err := json.NewDecoder(r.Body).Decode(&ev); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if ev.EventType == "" {
		http.Error(w, `{"error":"event_type required"}`, http.StatusBadRequest)
		return
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		http.Error(w, `{"error":"invalid payload"}`, http.StatusBadRequest)
		return
	}
	var tenantID uuid.UUID
	if slug, ok := payload["tenant_slug"].(string); ok && slug != "" {
		var resolved bool
		tenantID, resolved = d.resolveIntegrationTenantSlug(w, r, slug)
		if !resolved {
			return
		}
	}
	if tenantID == uuid.Nil {
		http.Error(w, `{"error":"tenant not found"}`, http.StatusBadRequest)
		return
	}
	raw, _ := json.Marshal(payload)
	_, err := d.Pool.Exec(r.Context(), `
		INSERT INTO integration_events(tenant_id, source, event_type, payload)
		VALUES($1, 'lumi', $2, $3)
	`, tenantID, ev.EventType, raw)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	synced := 0
	indexed := 0
	var glossaryMaps []map[string]interface{}
	if ev.EventType == "datalayer.catalog.sync_requested" {
		if ents, ok := payload["entities"].([]interface{}); ok {
			maps := make([]map[string]interface{}, 0, len(ents))
			for _, e := range ents {
				if m, ok := e.(map[string]interface{}); ok {
					maps = append(maps, m)
				}
			}
			synced, err = d.Catalog.ImportLumiEntities(r.Context(), tenantID, maps)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		if glossary, ok := payload["glossary"].([]interface{}); ok {
			entries := make([]rag.GlossaryEntry, 0, len(glossary))
			for _, g := range glossary {
				m, ok := g.(map[string]interface{})
				if !ok {
					continue
				}
				glossaryMaps = append(glossaryMaps, m)
				entries = append(entries, rag.GlossaryEntry{
					Title:   fmt.Sprint(m["title"]),
					Content: fmt.Sprint(m["content"]),
					Module:  fmt.Sprint(m["module"]),
				})
			}
			if err := rag.IndexGlossary(r.Context(), d.RAG, tenantID, entries); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			indexed = len(entries)
		}
		_ = d.Setup.PatchStatus(r.Context(), tenantID, "catalog_review", map[string]setup.StepState{
			"discovery": {Done: true},
		})
		d.syncNLEngineCatalog(r.Context(), tenantID, glossaryMaps)
		d.seedLumiMetrics(r.Context(), tenantID)
		d.enqueueCatalogEmbed(r.Context(), tenantID)
	}

	writeJSON(w, http.StatusAccepted, map[string]interface{}{
		"status":           "processed",
		"entities_synced":  synced,
		"glossary_indexed": indexed,
	})
}

func (d *Deps) ListAuditQueries(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	sessionID := r.URL.Query().Get("session_id")
	q := `SELECT id, message_id, sql_text, route, latency_ms, row_count, llm_provider, created_at
	      FROM query_audit_logs WHERE tenant_id=$1`
	args := []interface{}{tid}
	if sessionID != "" {
		q += ` AND message_id IN (SELECT id FROM chat_messages WHERE session_id=$2)`
		args = append(args, sessionID)
	}
	q += ` ORDER BY created_at DESC LIMIT 100`
	rows, err := d.Pool.Query(r.Context(), q, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type row struct {
		ID          uuid.UUID `json:"id"`
		MessageID   *uuid.UUID `json:"message_id"`
		SQLText     *string   `json:"sql_text"`
		Route       *string   `json:"route"`
		LatencyMs   *int      `json:"latency_ms"`
		RowCount    *int      `json:"row_count"`
		LLMProvider *string   `json:"llm_provider"`
		CreatedAt   string    `json:"created_at"`
	}
	var out []row
	for rows.Next() {
		var item row
		var created interface{}
		if err := rows.Scan(&item.ID, &item.MessageID, &item.SQLText, &item.Route, &item.LatencyMs, &item.RowCount, &item.LLMProvider, &created); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		item.CreatedAt = fmt.Sprint(created)
		out = append(out, item)
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) ListDocuments(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	rows, err := d.Pool.Query(r.Context(), `
		SELECT id, title, status, tags, created_at FROM documents WHERE tenant_id=$1 ORDER BY created_at DESC
	`, tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var id uuid.UUID
		var title, status string
		var tags []string
		var created interface{}
		if err := rows.Scan(&id, &title, &status, &tags, &created); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		out = append(out, map[string]interface{}{
			"id": id, "title": title, "status": status, "tags": tags, "created_at": created,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) ContextMappingStatus(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	st, err := d.Setup.GetStatus(r.Context(), tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"onboarding": st,
		"next_route": setup.NextRoute(st),
	})
}

func (d *Deps) LumiBootstrap(w http.ResponseWriter, r *http.Request) {
	if !d.requireIntegrationScope(w, r, apikeys.ScopeIntegrationBootstrap) {
		return
	}
	var req lumi.BootstrapRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	if req.Slug == "" {
		http.Error(w, `{"error":"slug required"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		req.Name = req.Slug
	}
	id, err := d.Tenants.Create(r.Context(), req.Name, req.Slug)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	resp := map[string]interface{}{"id": id, "slug": req.Slug}
	if d.APIKeys != nil {
		if created, err := d.APIKeys.Create(r.Context(), apikeys.CreateInput{
			TenantID: &id,
			Name:     "Lumi auto-provisioned",
			Scopes:   []string{apikeys.ScopeIntegrationToken, apikeys.ScopeIntegrationEvents},
			ConnectionProfile: apikeys.ConnectionProfile{
				Network: "docker",
				Notes:   "Created on Lumi bootstrap",
			},
		}); err == nil {
			resp["integration_api_key"] = created.Secret
		}
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (d *Deps) ListMetrics(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	list, err := d.Catalog.ListMetrics(r.Context(), tid, false)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (d *Deps) SeedMetrics(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	d.seedLumiMetrics(r.Context(), tid)
	st, _ := d.Setup.GetStatus(r.Context(), tid)
	if step, ok := st.Steps["kpis"]; ok {
		n, _ := d.Catalog.MetricsCount(r.Context(), tid)
		if n > 0 {
			step.Done = true
			st.Steps["kpis"] = step
			_ = d.Setup.SaveStatus(r.Context(), tid, st)
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (d *Deps) GoldenTestQuestions(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	connector := r.URL.Query().Get("connector")
	if connector == "" {
		connector = "lumi"
	}
	_ = tid
	questions, err := d.Golden.LoadQuestions(connector)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, questions)
}

func (d *Deps) GoldenTestRate(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var in struct {
		QuestionID string `json:"question_id"`
		Useful     bool   `json:"useful"`
		Connector  string `json:"connector"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}
	d.Golden.Rate(tid, in.QuestionID, in.Useful)
	score, _, _ := d.Golden.ScorePct(tid, in.Connector)
	_ = d.Golden.PersistScore(r.Context(), d.Setup, tid, score)
	writeJSON(w, http.StatusOK, map[string]interface{}{"score_pct": score})
}

func (d *Deps) GoldenTestScore(w http.ResponseWriter, r *http.Request) {
	tid, err := d.resolveTenantID(r)
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	connector := r.URL.Query().Get("connector")
	if connector == "" {
		connector = "lumi"
	}
	score, rated, _ := d.Golden.ScorePct(tid, connector)
	writeJSON(w, http.StatusOK, map[string]interface{}{"score_pct": score, "rated": rated})
}

func ParsePort(s string, def int) int {
	if s == "" {
		return def
	}
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil {
		return def
	}
	return n
}
