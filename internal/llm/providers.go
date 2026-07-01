package llm

import "github.com/Piuliss/erp-chat/internal/config"

// RegisterFromConfig builds the LLM provider registry from application config.
func RegisterFromConfig(cfg config.Config) *Registry {
	providers := []Provider{NewOllama(cfg.OllamaBaseURL, cfg.OllamaModel)}
	if cfg.OpenAIAPIKey != "" {
		providers = append(providers, NewOpenAICompatible(
			"openai", cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.OpenAIModel, cfg.OpenAIEmbeddingModel,
		))
	}
	if cfg.AnthropicAPIKey != "" {
		providers = append(providers, NewAnthropicProvider(cfg.AnthropicAPIKey, cfg.AnthropicBaseURL))
	}
	if cfg.MinimaxAPIKey != "" {
		providers = append(providers, NewOpenAICompatible(
			"minimax", cfg.MinimaxBaseURL, cfg.MinimaxAPIKey, cfg.MinimaxChatModel, cfg.MinimaxEmbeddingModel,
		))
	}
	return NewRegistry(providers, []string{cfg.DefaultLLM, "ollama", "openai", "minimax"})
}
