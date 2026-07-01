package llm

import "context"

type ollamaAdapter struct {
	inner         *OllamaProvider
	defaultModel  string
}

func NewOllama(baseURL, defaultModel string) Provider {
	return &ollamaAdapter{
		inner:        NewOllamaProvider(baseURL),
		defaultModel: defaultModel,
	}
}

func (a *ollamaAdapter) Name() string { return "ollama" }

func (a *ollamaAdapter) SupportsStreaming() bool { return false }

func (a *ollamaAdapter) Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	if req.Model == "" {
		req.Model = a.defaultModel
	}
	resp, err := a.inner.Complete(ctx, req)
	if err != nil {
		return resp, err
	}
	resp.Provider = a.Name()
	return resp, nil
}

func (a *ollamaAdapter) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	return a.inner.Embed(ctx, texts)
}

type openaiCompatAdapter struct {
	inner         *OpenAIProvider
	name          string
	defaultModel  string
	embeddingModel string
}

func NewOpenAICompatible(name, baseURL, apiKey, defaultModel, embeddingModel string) Provider {
	return &openaiCompatAdapter{
		inner:          NewOpenAIProvider(apiKey, baseURL),
		name:           name,
		defaultModel:   defaultModel,
		embeddingModel: embeddingModel,
	}
}

func (a *openaiCompatAdapter) Name() string { return a.name }

func (a *openaiCompatAdapter) SupportsStreaming() bool { return false }

func (a *openaiCompatAdapter) Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	if req.Model == "" {
		req.Model = a.defaultModel
	}
	resp, err := a.inner.Complete(ctx, req)
	if err != nil {
		return resp, err
	}
	resp.Provider = a.Name()
	return resp, nil
}

func (a *openaiCompatAdapter) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	return a.inner.EmbedWithModel(ctx, texts, a.embeddingModel)
}
