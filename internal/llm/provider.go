package llm

import (
	"context"
	"fmt"
)

type CompletionRequest struct {
	Model       string
	Messages    []Message
	Temperature float64
	MaxTokens   int
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type CompletionResponse struct {
	Content  string
	Provider string
	Model    string
}

type Provider interface {
	Name() string
	Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error)
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	SupportsStreaming() bool
}

type Registry struct {
	providers map[string]Provider
	fallback  []string
}

func NewRegistry(providers []Provider, fallback []string) *Registry {
	m := make(map[string]Provider, len(providers))
	for _, p := range providers {
		m[p.Name()] = p
	}
	return &Registry{providers: m, fallback: fallback}
}

func (r *Registry) Get(name string) (Provider, error) {
	if p, ok := r.providers[name]; ok {
		return p, nil
	}
	for _, fb := range r.fallback {
		if p, ok := r.providers[fb]; ok {
			return p, nil
		}
	}
	return nil, fmt.Errorf("no llm provider available for %q", name)
}

func (r *Registry) Complete(ctx context.Context, providerName string, req CompletionRequest) (CompletionResponse, error) {
	p, err := r.Get(providerName)
	if err != nil {
		return CompletionResponse{}, err
	}
	resp, err := p.Complete(ctx, req)
	if err != nil {
		return resp, err
	}
	resp.Content = NormalizeCompletionContent(resp.Content)
	return resp, nil
}

func (r *Registry) Embed(ctx context.Context, providerName string, texts []string) ([][]float32, error) {
	p, err := r.Get(providerName)
	if err != nil {
		return nil, err
	}
	return p.Embed(ctx, texts)
}
