package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// mockServer returns an httptest.Server that records the last request and
// responds with the given status and body. It returns a getter that yields
// the captured request after the HTTP call has completed.
func mockServer(t *testing.T, status int, body string) (*httptest.Server, func() *http.Request) {
	t.Helper()
	var captured *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, func() *http.Request { return captured }
}

func TestOpenAICompatibleAuthHeader(t *testing.T) {
	srv, getReq := mockServer(t, 200, `{"choices":[{"message":{"content":"hi"}}]}`)
	p := &OpenAICompatible{provider: stableOpenAI, cfg: ProviderConfig{APIKey: "sk-test", BaseURL: srv.URL}}
	out, err := p.Complete(context.Background(), "gpt-4o", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if out != "hi" {
		t.Errorf("got %q, want hi", out)
	}
	if got := getReq().Header.Get("Authorization"); got != "Bearer sk-test" {
		t.Errorf("Authorization header = %q", got)
	}
}

func TestOpenAICompatibleNoKeyNoAuthHeader(t *testing.T) {
	srv, getReq := mockServer(t, 200, `{"choices":[{"message":{"content":"hi"}}]}`)
	p := &OpenAICompatible{provider: stableCompatible, cfg: ProviderConfig{BaseURL: srv.URL}}
	if _, err := p.Complete(context.Background(), "m", "hello"); err != nil {
		t.Fatal(err)
	}
	if got := getReq().Header.Get("Authorization"); got != "" {
		t.Errorf("expected no Authorization header, got %q", got)
	}
}

func TestAnthropicAuthHeaders(t *testing.T) {
	srv, getReq := mockServer(t, 200, `{"content":[{"text":"ok"}]}`)
	p := &AnthropicProvider{cfg: ProviderConfig{APIKey: "sk-ant"}, endpoint: srv.URL}
	out, err := p.Complete(context.Background(), "claude-sonnet-4-5", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if out != "ok" {
		t.Errorf("got %q, want ok", out)
	}
	if got := getReq().Header.Get("x-api-key"); got != "sk-ant" {
		t.Errorf("x-api-key header = %q", got)
	}
	if got := getReq().Header.Get("anthropic-version"); got != "2023-06-01" {
		t.Errorf("anthropic-version header = %q", got)
	}
}

func TestAzureUsesDeploymentInURL(t *testing.T) {
	srv, getReq := mockServer(t, 200, `{"choices":[{"message":{"content":"ok"}}]}`)
	p := &AzureOpenAIProvider{cfg: ProviderConfig{
		APIKey:     "azure-key",
		BaseURL:    srv.URL + "/openai",
		Deployment: "my-deploy",
		APIVersion: "2024-06-01",
	}}
	if _, err := p.Complete(context.Background(), "ignored", "hello"); err != nil {
		t.Fatal(err)
	}
	req := getReq()
	if !strings.Contains(req.URL.Path, "/openai/deployments/my-deploy/chat/completions") {
		t.Errorf("URL path = %q, want deployment in path", req.URL.Path)
	}
	if got := req.URL.Query().Get("api-version"); got != "2024-06-01" {
		t.Errorf("api-version = %q", got)
	}
	if got := req.Header.Get("api-key"); got != "azure-key" {
		t.Errorf("api-key header = %q", got)
	}
}

func TestAzureDeploymentFallbackToModel(t *testing.T) {
	srv, getReq := mockServer(t, 200, `{"choices":[{"message":{"content":"ok"}}]}`)
	p := &AzureOpenAIProvider{cfg: ProviderConfig{
		APIKey:  "azure-key",
		BaseURL: srv.URL,
	}}
	if _, err := p.Complete(context.Background(), "gpt-4o", "hello"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(getReq().URL.Path, "/openai/deployments/gpt-4o/chat/completions") {
		t.Errorf("URL path = %q, want model fallback deployment", getReq().URL.Path)
	}
}

func TestOllamaNoKey(t *testing.T) {
	srv, getReq := mockServer(t, 200, `{"message":{"content":"ok"}}`)
	p := &OllamaProvider{cfg: ProviderConfig{BaseURL: srv.URL}}
	out, err := p.Complete(context.Background(), "llama3", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if out != "ok" {
		t.Errorf("got %q, want ok", out)
	}
	if got := getReq().Header.Get("Authorization"); got != "" {
		t.Errorf("expected no Authorization header, got %q", got)
	}
}

func TestOllamaListModels(t *testing.T) {
	srv, _ := mockServer(t, 200, `{"models":[{"name":"llama3"},{"name":"mistral"}]}`)
	p := &OllamaProvider{cfg: ProviderConfig{BaseURL: srv.URL}}
	models, err := p.ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 || models[0] != "llama3" {
		t.Errorf("unexpected models: %v", models)
	}
}

func TestOpenAICompatibleListModels(t *testing.T) {
	srv, _ := mockServer(t, 200, `{"data":[{"id":"m1"},{"id":"m2"}]}`)
	p := &OpenAICompatible{provider: stableCompatible, cfg: ProviderConfig{BaseURL: srv.URL}}
	models, err := p.ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 || models[0] != "m1" {
		t.Errorf("unexpected models: %v", models)
	}
}

func TestProviderErrorsOnHTTPError(t *testing.T) {
	srv, _ := mockServer(t, 401, `{"error":"unauthorized"}`)
	p := &OpenAICompatible{provider: stableOpenAI, cfg: ProviderConfig{APIKey: "bad", BaseURL: srv.URL}}
	if _, err := p.Complete(context.Background(), "gpt-4o", "hello"); err == nil {
		t.Fatal("expected error on 401")
	}
}

func TestGeminiUsesKeyInQuery(t *testing.T) {
	srv, getReq := mockServer(t, 200, `{"candidates":[{"content":{"parts":[{"text":"ok"}]}}]}`)
	p := &GeminiProvider{cfg: ProviderConfig{APIKey: "g-key"}, endpoint: srv.URL}
	out, err := p.Complete(context.Background(), "gemini-1.5-pro", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if out != "ok" {
		t.Errorf("got %q, want ok", out)
	}
	if got := getReq().URL.Query().Get("key"); got != "g-key" {
		t.Errorf("key query param = %q", got)
	}
}

func TestNewProviderUnknown(t *testing.T) {
	if _, err := newProvider("nope", ProviderConfig{}); err == nil {
		t.Fatal("expected error for unknown provider")
	}
}

func TestOpenAICompatibleTestConnection(t *testing.T) {
	srv, _ := mockServer(t, 200, `{"choices":[{"message":{"content":"OK"}}]}`)
	p := &OpenAICompatible{provider: stableOpenAI, cfg: ProviderConfig{APIKey: "sk", BaseURL: srv.URL}}
	if err := p.TestConnection(context.Background(), "gpt-4o"); err != nil {
		t.Fatal(err)
	}
	if err := p.TestConnection(context.Background(), ""); err == nil {
		t.Fatal("expected error when model is empty")
	}
}
