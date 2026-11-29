package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ProviderInfo describes a provider's capabilities for the UI.
type ProviderInfo struct {
	Name            string   `json:"name"`
	Label           string   `json:"label"`
	RequiresKey     bool     `json:"requiresKey"`
	SupportsDiscovery bool   `json:"supportsDiscovery"`
	DefaultBaseURL   string   `json:"defaultBaseUrl,omitempty"`
	RequiresBaseURL  bool     `json:"requiresBaseUrl"`
	ModelPlaceholder  string   `json:"modelPlaceholder,omitempty"`
}

// ProviderConfig carries the connection details for a provider instance.
type ProviderConfig struct {
	APIKey      string
	BaseURL     string
	Deployment  string // Azure-specific: deployment name
	APIVersion  string // Azure/AI-compatible API version
}

// Provider is the interface every AI provider adapter must implement.
// It abstracts authentication and request format differences across providers.
type Provider interface {
	Name() string
	// Complete sends a chat completion request and returns the text.
	Complete(ctx context.Context, model, prompt string) (string, error)
	// TestConnection issues a minimal request to verify credentials+endpoint.
	TestConnection(ctx context.Context, model string) error
	// ListModels returns discoverable models, or ErrNoDiscovery if unsupported.
	ListModels(ctx context.Context) ([]string, error)
}

// ErrNoDiscovery is returned by providers that do not support model discovery.
var ErrNoDiscovery = fmt.Errorf("model discovery not supported by this provider")

// ProviderFactory builds a Provider from a config.
type ProviderFactory func(cfg ProviderConfig) Provider

// providerMeta associates a factory with UI-facing metadata.
type providerMeta struct {
	factory ProviderFactory
	info    ProviderInfo
}

// providers maps provider names to constructors and metadata.
var providers = map[string]providerMeta{
	"openai": {
		factory: func(c ProviderConfig) Provider {
			if c.BaseURL == "" {
				c.BaseURL = "https://api.openai.com/v1"
			}
			return &OpenAICompatible{provider: stableOpenAI, cfg: c}
		},
		info: ProviderInfo{Name: "openai", Label: "OpenAI", RequiresKey: true, DefaultBaseURL: "https://api.openai.com/v1", ModelPlaceholder: "gpt-4o"},
	},
	"anthropic": {
		factory: func(c ProviderConfig) Provider { return &AnthropicProvider{cfg: c} },
		info: ProviderInfo{Name: "anthropic", Label: "Anthropic", RequiresKey: true, ModelPlaceholder: "claude-sonnet-4-5"},
	},
	"gemini": {
		factory: func(c ProviderConfig) Provider { return &GeminiProvider{cfg: c} },
		info: ProviderInfo{Name: "gemini", Label: "Google Gemini", RequiresKey: true, ModelPlaceholder: "gemini-1.5-pro"},
	},
	"azureopenai": {
		factory: func(c ProviderConfig) Provider { return &AzureOpenAIProvider{cfg: c} },
		info: ProviderInfo{Name: "azureopenai", Label: "Azure OpenAI", RequiresKey: true, RequiresBaseURL: true, ModelPlaceholder: "gpt-4o"},
	},
	"groq": {
		factory: func(c ProviderConfig) Provider {
			if c.BaseURL == "" {
				c.BaseURL = "https://api.groq.com/openai/v1"
			}
			return &OpenAICompatible{provider: stableGroq, cfg: c}
		},
		info: ProviderInfo{Name: "groq", Label: "Groq", RequiresKey: true, DefaultBaseURL: "https://api.groq.com/openai/v1", ModelPlaceholder: "llama-3.3-70b-versatile"},
	},
	"openai-compatible": {
		factory: func(c ProviderConfig) Provider {
			return &OpenAICompatible{provider: stableCompatible, cfg: c}
		},
		info: ProviderInfo{Name: "openai-compatible", Label: "OpenAI-Compatible", RequiresKey: true, RequiresBaseURL: true, SupportsDiscovery: true, ModelPlaceholder: "model-identifier"},
	},
	"ollama": {
		factory: func(c ProviderConfig) Provider {
			if c.BaseURL == "" {
				c.BaseURL = "http://localhost:11434"
			}
			return &OllamaProvider{cfg: c}
		},
		info: ProviderInfo{Name: "ollama", Label: "Ollama (local)", RequiresKey: false, RequiresBaseURL: true, SupportsDiscovery: true, DefaultBaseURL: "http://localhost:11434", ModelPlaceholder: "llama3"},
	},
}

// providerKind classifies the wire format for OpenAI-compatible adapters.
type providerKind int

const (
	stableOpenAI providerKind = iota
	stableGroq
	stableCompatible
)

// providersList returns provider names in a stable order.
func providersList() []string {
	return []string{"openai", "anthropic", "gemini", "azureopenai", "groq", "openai-compatible", "ollama"}
}

// providerInfoList returns metadata for all providers.
func providerInfoList() []ProviderInfo {
	out := make([]ProviderInfo, 0, len(providersList()))
	for _, name := range providersList() {
		if m, ok := providers[name]; ok {
			out = append(out, m.info)
		}
	}
	return out
}

// newProvider constructs a provider by name with the given config.
func newProvider(name string, cfg ProviderConfig) (Provider, error) {
	m, ok := providers[name]
	if !ok {
		return nil, unknownProviderError{Provider: name}
	}
	return m.factory(cfg), nil
}

// ---- OpenAI-compatible wire format (OpenAI, Groq, custom endpoints) ----

type OpenAICompatible struct {
	provider providerKind
	cfg      ProviderConfig
}

func (p *OpenAICompatible) Name() string { return "openai-compatible" }

func (p *OpenAICompatible) base() string {
	if p.cfg.BaseURL != "" {
		return strings.TrimRight(p.cfg.BaseURL, "/")
	}
	return "https://api.openai.com/v1"
}

func (p *OpenAICompatible) Complete(ctx context.Context, model, prompt string) (string, error) {
	body := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "You are DevLens, an architecture analysis assistant. Be factual and concise."},
			{"role": "user", "content": prompt},
		},
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.base()+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
	}
	httpClient := &http.Client{Timeout: 60 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("openai-compatible API returned %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("no completion choices returned")
	}
	return out.Choices[0].Message.Content, nil
}

func (p *OpenAICompatible) TestConnection(ctx context.Context, model string) error {
	if model == "" {
		return fmt.Errorf("a model is required to test the connection")
	}
	if _, err := p.Complete(ctx, model, "Reply with OK"); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	return nil
}

func (p *OpenAICompatible) ListModels(ctx context.Context) ([]string, error) {
	// Only self-hosted compatible endpoints expose /models; for OpenAI/Groq
	// the /models endpoint requires a key and is not guaranteed.
	if p.provider == stableCompatible {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.base()+"/models", nil)
		if err != nil {
			return nil, err
		}
		if p.cfg.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
		}
		httpClient := &http.Client{Timeout: 15 * time.Second}
		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return nil, fmt.Errorf("models endpoint returned %d", resp.StatusCode)
		}
		var out struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return nil, err
		}
		names := make([]string, 0, len(out.Data))
		for _, m := range out.Data {
			if m.ID != "" {
				names = append(names, m.ID)
			}
		}
		if len(names) == 0 {
			return nil, fmt.Errorf("models endpoint returned no models")
		}
		return names, nil
	}
	return nil, ErrNoDiscovery
}

// ---- Anthropic ----

type AnthropicProvider struct {
	cfg ProviderConfig
	endpoint string // overridable for tests; defaults to production
}

func (p *AnthropicProvider) Name() string { return "anthropic" }

func (p *AnthropicProvider) endpointURL() string {
	if p.endpoint != "" {
		return p.endpoint
	}
	return "https://api.anthropic.com/v1/messages"
}

func (p *AnthropicProvider) Complete(ctx context.Context, model, prompt string) (string, error) {
	body := map[string]any{
		"model":      model,
		"max_tokens": 1024,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpointURL(), bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.cfg.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	httpClient := &http.Client{Timeout: 60 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("anthropic API returned %d", resp.StatusCode)
	}
	var out struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Content) == 0 {
		return "", fmt.Errorf("no content returned")
	}
	return out.Content[0].Text, nil
}

func (p *AnthropicProvider) TestConnection(ctx context.Context, model string) error {
	if model == "" {
		return fmt.Errorf("a model is required to test the connection")
	}
	if _, err := p.Complete(ctx, model, "Reply with OK"); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	return nil
}

func (p *AnthropicProvider) ListModels(ctx context.Context) ([]string, error) {
	return nil, ErrNoDiscovery
}

// ---- Google Gemini ----

type GeminiProvider struct {
	cfg ProviderConfig
	endpoint string // overridable for tests; defaults to production
}

func (p *GeminiProvider) Name() string { return "gemini" }

func (p *GeminiProvider) base() string {
	if p.endpoint != "" {
		return p.endpoint
	}
	return "https://generativelanguage.googleapis.com/v1beta"
}

func (p *GeminiProvider) Complete(ctx context.Context, model, prompt string) (string, error) {
	body := map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
	}
	b, _ := json.Marshal(body)
	u := fmt.Sprintf("%s/models/%s:generateContent?key=%s", p.base(), model, p.cfg.APIKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	httpClient := &http.Client{Timeout: 60 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("gemini API returned %d", resp.StatusCode)
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Candidates) == 0 || len(out.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no candidates returned")
	}
	return out.Candidates[0].Content.Parts[0].Text, nil
}

func (p *GeminiProvider) TestConnection(ctx context.Context, model string) error {
	if model == "" {
		return fmt.Errorf("a model is required to test the connection")
	}
	if _, err := p.Complete(ctx, model, "Reply with OK"); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	return nil
}

func (p *GeminiProvider) ListModels(ctx context.Context) ([]string, error) {
	return nil, ErrNoDiscovery
}

// ---- Azure OpenAI ----

type AzureOpenAIProvider struct {
	cfg ProviderConfig
}

func (p *AzureOpenAIProvider) Name() string { return "azureopenai" }

// azureURL builds the Azure OpenAI chat-completions URL for a deployment.
func (p *AzureOpenAIProvider) azureURL() string {
	base := strings.TrimRight(p.cfg.BaseURL, "/")
	if p.cfg.Deployment != "" {
		base += "/openai/deployments/" + url.PathEscape(p.cfg.Deployment)
	}
	return base + "/chat/completions"
}

func (p *AzureOpenAIProvider) Complete(ctx context.Context, model, prompt string) (string, error) {
	// Azure ignores the "model" field; the deployment is in the URL. If a
	// deployment is not set, fall back to using the model name as deployment.
	deployment := p.cfg.Deployment
	if deployment == "" {
		deployment = model
	}
	body := map[string]any{
		"messages": []map[string]string{
			{"role": "system", "content": "You are DevLens, an architecture analysis assistant. Be factual and concise."},
			{"role": "user", "content": prompt},
		},
	}
	b, _ := json.Marshal(body)
	raw := strings.TrimRight(p.cfg.BaseURL, "/")
	u := raw + "/openai/deployments/" + url.PathEscape(deployment) + "/chat/completions"
	if p.cfg.APIVersion != "" {
		u += "?api-version=" + url.QueryEscape(p.cfg.APIVersion)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", p.cfg.APIKey)
	httpClient := &http.Client{Timeout: 60 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("azure openai API returned %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("no completion choices returned")
	}
	return out.Choices[0].Message.Content, nil
}

func (p *AzureOpenAIProvider) TestConnection(ctx context.Context, model string) error {
	if p.cfg.BaseURL == "" {
		return fmt.Errorf("an Azure endpoint is required")
	}
	if model == "" {
		return fmt.Errorf("a deployment or model is required to test the connection")
	}
	if _, err := p.Complete(ctx, model, "Reply with OK"); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	return nil
}

func (p *AzureOpenAIProvider) ListModels(ctx context.Context) ([]string, error) {
	return nil, ErrNoDiscovery
}

// ---- Ollama (local) ----

type OllamaProvider struct {
	cfg ProviderConfig
}

func (p *OllamaProvider) Name() string { return "ollama" }

func (p *OllamaProvider) base() string {
	if p.cfg.BaseURL != "" {
		return strings.TrimRight(p.cfg.BaseURL, "/")
	}
	return "http://localhost:11434"
}

func (p *OllamaProvider) Complete(ctx context.Context, model, prompt string) (string, error) {
	body := map[string]any{
		"model":  model,
		"prompt": prompt,
		"stream": false,
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.base()+"/api/chat", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	httpClient := &http.Client{Timeout: 120 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("ollama API returned %d", resp.StatusCode)
	}
	var out struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.Message.Content == "" {
		return "", fmt.Errorf("ollama returned empty content")
	}
	return out.Message.Content, nil
}

func (p *OllamaProvider) TestConnection(ctx context.Context, model string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.base()+"/api/tags", nil)
	if err != nil {
		return err
	}
	httpClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("ollama endpoint unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("ollama endpoint returned %d", resp.StatusCode)
	}
	if model != "" {
		if _, err := p.Complete(ctx, model, "Reply with OK"); err != nil {
			return fmt.Errorf("connection test failed: %w", err)
		}
	}
	return nil
}

func (p *OllamaProvider) ListModels(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.base()+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	httpClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ollama tags endpoint returned %d", resp.StatusCode)
	}
	var out struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(out.Models))
	for _, m := range out.Models {
		if m.Name != "" {
			names = append(names, m.Name)
		}
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("ollama returned no models")
	}
	return names, nil
}
