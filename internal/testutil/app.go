package testutil

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Piuliss/erp-chat/internal/api"
	"github.com/Piuliss/erp-chat/internal/api/handlers"
	"github.com/Piuliss/erp-chat/internal/apikeys"
	"github.com/Piuliss/erp-chat/internal/catalog"
	"github.com/Piuliss/erp-chat/internal/chat"
	"github.com/Piuliss/erp-chat/internal/config"
	"github.com/Piuliss/erp-chat/internal/connectors"
	"github.com/Piuliss/erp-chat/internal/db"
	"github.com/Piuliss/erp-chat/internal/integrations/lumi"
	"github.com/Piuliss/erp-chat/internal/jobs"
	"github.com/Piuliss/erp-chat/internal/llm"
	"github.com/Piuliss/erp-chat/internal/nlengine"
	"github.com/Piuliss/erp-chat/internal/rag"
	"github.com/Piuliss/erp-chat/internal/savedcharts"
	"github.com/Piuliss/erp-chat/internal/setup"
	"github.com/Piuliss/erp-chat/internal/widget"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestConfig returns a minimal config suitable for integration tests.
func TestConfig() config.Config {
	encKey := os.Getenv("DATA_SOURCE_ENCRYPTION_KEY")
	if encKey == "" {
		encKey = "01234567890123456789012345678901"
	}
	return config.Config{
		HTTPAddr:          ":0",
		JWTSecret:         "integration-test-secret",
		JWTIssuer:         "erp-chat-test",
		DevAuthBypass:     true,
		LumiServiceKey:    firstNonEmpty(os.Getenv("LUMI_SERVICE_KEY"), "lumi-dev-key"),
		DataSourceEncKey:  encKey,
		DefaultLLM:        "ollama",
		WidgetTokenSecret: "widget-integration-secret",
		WidgetAppURL:      "http://localhost:3001",
		OllamaBaseURL:     "http://localhost:11434",
		NLEngineURL:       firstNonEmpty(os.Getenv("NL_ENGINE_URL"), "http://localhost:8000"),
		RateLimitChat:     1000,
		RateLimitWidget:   1000,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// MustPool connects to DATABASE_URL (or local default) and runs migrations.
func MustPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://erpchat:erpchat@localhost:5434/erpchat?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Skipf("database unavailable (%v); set DATABASE_URL or start docker compose", err)
	}
	if err := db.RunMigrations(pool, migrationsDir()); err != nil {
		pool.Close()
		t.Fatalf("migrate: %v", err)
	}
	if err := db.SeedDemoTenant(ctx, pool); err != nil {
		pool.Close()
		t.Fatalf("seed demo tenant: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// NewTestServer builds a full API router backed by the given pool.
func NewTestServer(t *testing.T, pool *pgxpool.Pool) *httptest.Server {
	t.Helper()
	cfg := TestConfig()
	providers := []llm.Provider{llm.NewOllama(cfg.OllamaBaseURL, "llama3.2")}
	llmReg := llm.NewRegistry(providers, []string{cfg.DefaultLLM, "ollama"})
	connReg := connectors.NewRegistry()
	catalogSvc := catalog.NewService(pool, connReg)
	ragSvc := rag.NewService(pool, llmReg, cfg.DefaultLLM)
	nlEngine := nlengine.New(cfg.NLEngineURL, cfg.NLEngineKey)
	chatSvc := chat.NewService(pool, llmReg, catalogSvc, ragSvc, nlEngine, cfg.DefaultLLM)
	setupSvc := setup.NewService(pool)
	goldenSvc := setup.NewGoldenService()
	widgetSvc := widget.NewService(pool, cfg.WidgetTokenSecret)
	jobsProc := jobs.NewProcessor(pool, cfg, catalogSvc, ragSvc, llmReg)
	tenantStore := handlers.NewTenantStore(pool)
	lumiSvc := lumi.NewIntegrationService(cfg.LumiServiceKey, cfg.JWTSecret, cfg.JWTIssuer, tenantStore.GetBySlug)
	apiKeySvc := apikeys.NewService(pool)
	savedChartsSvc := savedcharts.NewService(pool)

	deps := &handlers.Deps{
		Pool:       pool,
		Tenants:    tenantStore,
		Sources:    handlers.NewDataSourceStore(pool, cfg.DataSourceEncKey),
		Catalog:    catalogSvc,
		Chat:       chatSvc,
		Setup:      setupSvc,
		Golden:     goldenSvc,
		Widget:     widgetSvc,
		RAG:        ragSvc,
		SavedCharts: savedChartsSvc,
		Lumi:       lumiSvc,
		APIKeys:    apiKeySvc,
		NLEngine:   nlEngine,
		Jobs:       jobsProc,
		ConnReg:    connReg,
		LLMReg:     llmReg,
		DefaultLLM: cfg.DefaultLLM,
		DevBypass:  cfg.DevAuthBypass,
		EncKey:     cfg.DataSourceEncKey,
		Limiter:    nil,
		WidgetApp:  cfg.WidgetAppURL,
		RateChat:   cfg.RateLimitChat,
		RateWidget: cfg.RateLimitWidget,
		LumiKey:    cfg.LumiServiceKey,
	}
	router := api.NewRouter(cfg, deps)
	return httptest.NewServer(router)
}

func migrationsDir() string {
	if d := os.Getenv("MIGRATIONS_DIR"); d != "" {
		return d
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "migrations"
	}
	dir := cwd
	for i := 0; i < 6; i++ {
		candidate := filepath.Join(dir, "migrations")
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "migrations"
}
