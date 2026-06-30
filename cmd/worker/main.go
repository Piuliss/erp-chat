package main

import (
	"context"
	"log"
	"time"

	"github.com/Piuliss/erp-chat/internal/catalog"
	"github.com/Piuliss/erp-chat/internal/config"
	"github.com/Piuliss/erp-chat/internal/connectors"
	"github.com/Piuliss/erp-chat/internal/db"
	"github.com/Piuliss/erp-chat/internal/jobs"
	"github.com/Piuliss/erp-chat/internal/llm"
	"github.com/Piuliss/erp-chat/internal/rag"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	providers := []llm.Provider{llm.NewOllama(cfg.OllamaBaseURL, "llama3.2")}
	if cfg.OpenAIAPIKey != "" {
		providers = append(providers, llm.NewOpenAICompatible("openai", cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, "gpt-4o-mini", "text-embedding-3-small"))
	}
	llmReg := llm.NewRegistry(providers, []string{cfg.DefaultLLM, "ollama", "openai"})
	connReg := connectors.NewRegistry()
	catalogSvc := catalog.NewService(pool, connReg)
	ragSvc := rag.NewService(pool, llmReg, cfg.DefaultLLM)

	processor := jobs.NewProcessor(pool, cfg, catalogSvc, ragSvc, llmReg)
	log.Println("worker started")
	for {
		if err := processor.RunOnce(ctx); err != nil {
			log.Printf("worker error: %v", err)
		}
		time.Sleep(5 * time.Second)
	}
}
