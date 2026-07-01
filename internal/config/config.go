package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Env               string
	HTTPAddr          string
	DatabaseURL       string
	RedisURL          string
	JWTSecret         string
	JWTIssuer         string
	DevAuthBypass     bool
	GoTrueURL         string
	OllamaBaseURL     string
	OllamaModel       string
	OpenAIAPIKey      string
	OpenAIBaseURL     string
	OpenAIModel       string
	OpenAIEmbeddingModel string
	AnthropicAPIKey   string
	AnthropicBaseURL  string
	MinimaxAPIKey     string
	MinimaxBaseURL    string
	MinimaxChatModel  string
	MinimaxEmbeddingModel string
	DefaultLLM        string
	MigrationsDir     string
	WidgetTokenSecret string
	LumiServiceKey    string
	DataSourceEncKey  string
	WidgetAppURL      string
	RateLimitChat     int
	RateLimitWidget   int
	NLEngineURL       string
	NLEngineKey       string
}

func Load() (Config, error) {
	port, _ := strconv.Atoi(getEnv("API_PORT", "8080"))
	cfg := Config{
		Env:               getEnv("APP_ENV", "development"),
		HTTPAddr:          ":" + strconv.Itoa(port),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		RedisURL:          getEnv("REDIS_URL", "redis://redis:6379/0"),
		JWTSecret:         firstNonEmpty(os.Getenv("GOTRUE_JWT_SECRET"), os.Getenv("JWT_SECRET")),
		JWTIssuer:         getEnv("GOTRUE_JWT_ISSUER", "erp-chat"),
		DevAuthBypass:     getEnv("DEV_AUTH_BYPASS", "true") == "true",
		GoTrueURL:         getEnv("GOTRUE_URL", "http://gotrue:9999"),
		OllamaBaseURL:     getEnv("OLLAMA_URL", "http://ollama:11434"),
		OllamaModel:       getEnv("OLLAMA_MODEL", "llama3.2"),
		OpenAIAPIKey:      os.Getenv("OPENAI_API_KEY"),
		OpenAIBaseURL:     getEnv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		OpenAIModel:       getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		OpenAIEmbeddingModel: getEnv("OPENAI_EMBEDDING_MODEL", "text-embedding-3-small"),
		AnthropicAPIKey:   os.Getenv("ANTHROPIC_API_KEY"),
		AnthropicBaseURL:  getEnv("ANTHROPIC_BASE_URL", "https://api.anthropic.com/v1"),
		MinimaxAPIKey:     os.Getenv("MINIMAX_API_KEY"),
		MinimaxBaseURL:    getEnv("MINIMAX_BASE_URL", "https://api.minimax.io/v1"),
		MinimaxChatModel:  getEnv("MINIMAX_CHAT_MODEL", "MiniMax-M2.5"),
		MinimaxEmbeddingModel: getEnv("MINIMAX_EMBEDDING_MODEL", "embo-01"),
		DefaultLLM:        getEnv("DEFAULT_LLM", "ollama"),
		MigrationsDir:     getEnv("MIGRATIONS_DIR", "migrations"),
		WidgetTokenSecret: getEnv("WIDGET_TOKEN_SECRET", "dev-widget-secret-change-me"),
		LumiServiceKey:    os.Getenv("LUMI_SERVICE_KEY"),
		DataSourceEncKey:  os.Getenv("DATA_SOURCE_ENCRYPTION_KEY"),
		WidgetAppURL:      getEnv("WIDGET_APP_URL", "http://localhost:3001"),
		RateLimitChat:     atoiDefault(getEnv("RATE_LIMIT_CHAT_PER_MIN", "60"), 60),
		RateLimitWidget:   atoiDefault(getEnv("RATE_LIMIT_WIDGET_PER_MIN", "30"), 30),
		NLEngineURL:       getEnv("NL_ENGINE_URL", "http://nl-engine:8000"),
		NLEngineKey:       getEnv("NL_ENGINE_SERVICE_KEY", "nl-engine-dev-key"),
	}
	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return cfg, fmt.Errorf("GOTRUE_JWT_SECRET is required")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func atoiDefault(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
