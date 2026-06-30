package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Piuliss/erp-chat/internal/api"
	"github.com/Piuliss/erp-chat/internal/api/handlers"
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
	"github.com/Piuliss/erp-chat/internal/ratelimit"
	"github.com/Piuliss/erp-chat/internal/setup"
	"github.com/Piuliss/erp-chat/internal/widget"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := db.SeedDemoTenant(ctx, pool); err != nil {
		log.Printf("seed demo tenant: %v", err)
	}

	providers := []llm.Provider{llm.NewOllama(cfg.OllamaBaseURL, "llama3.2")}
	if cfg.OpenAIAPIKey != "" {
		providers = append(providers, llm.NewOpenAICompatible("openai", cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, "gpt-4o-mini", "text-embedding-3-small"))
	}
	if cfg.AnthropicAPIKey != "" {
		providers = append(providers, llm.NewAnthropicProvider(cfg.AnthropicAPIKey, cfg.AnthropicBaseURL))
	}
	if cfg.MinimaxAPIKey != "" {
		providers = append(providers, llm.NewOpenAICompatible("minimax", cfg.MinimaxBaseURL, cfg.MinimaxAPIKey, "abab6.5s-chat", "embo-01"))
	}
	llmReg := llm.NewRegistry(providers, []string{cfg.DefaultLLM, "ollama", "openai"})

	connReg := connectors.NewRegistry()
	catalogSvc := catalog.NewService(pool, connReg)
	ragSvc := rag.NewService(pool, llmReg, cfg.DefaultLLM)
	nlEngine := nlengine.New(cfg.NLEngineURL, cfg.NLEngineKey)
	chatSvc := chat.NewService(pool, llmReg, catalogSvc, ragSvc, nlEngine, cfg.DefaultLLM)
	setupSvc := setup.NewService(pool)
	goldenSvc := setup.NewGoldenService()
	widgetSvc := widget.NewService(pool, cfg.WidgetTokenSecret)
	jobsProc := jobs.NewProcessor(pool, cfg, catalogSvc, ragSvc, llmReg)

	limiter, _ := ratelimit.New(cfg.RedisURL)

	tenantStore := handlers.NewTenantStore(pool)
	lumiSvc := lumi.NewIntegrationService(cfg.LumiServiceKey, cfg.JWTSecret, cfg.JWTIssuer, tenantStore.GetBySlug)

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
		Lumi:       lumiSvc,
		NLEngine:   nlEngine,
		Jobs:       jobsProc,
		ConnReg:    connReg,
		LLMReg:     llmReg,
		DefaultLLM: cfg.DefaultLLM,
		DevBypass:  cfg.DevAuthBypass,
		EncKey:     cfg.DataSourceEncKey,
		Limiter:    limiter,
		WidgetApp:  cfg.WidgetAppURL,
		RateChat:   cfg.RateLimitChat,
		RateWidget: cfg.RateLimitWidget,
		LumiKey:    cfg.LumiServiceKey,
	}

	router := api.NewRouter(cfg, deps)
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: router}

	go func() {
		log.Printf("api listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shCtx)
}
