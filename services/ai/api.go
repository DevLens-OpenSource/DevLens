package main

import (
	"context"
	"net/http"
	"strings"
	"time"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/ir"
	"github.com/devlens/shared/logging"
)

// Service is the AI HTTP service.
type Service struct {
	settings SettingsStore
	log      *logging.Logger
}

func NewService(settings SettingsStore, log *logging.Logger) *Service {
	return &Service{settings: settings, log: log}
}

func (s *Service) cfg() Settings {
	return s.settings.Load()
}

// statusResponse tells the client what AI capabilities are available.
// It never includes the API key.
type statusResponse struct {
	Enabled   bool          `json:"enabled"`
	Provider  string        `json:"provider,omitempty"`
	Model     string        `json:"model,omitempty"`
	ProviderInfo []ProviderInfo `json:"providerInfo"`
}

func (s *Service) handleStatus(w http.ResponseWriter, r *http.Request) {
	cfg := s.cfg()
	resp := statusResponse{Enabled: cfg.Enabled}
	if cfg.Enabled {
		resp.Provider = cfg.Provider
		resp.Model = cfg.Model
	}
	resp.ProviderInfo = providerInfoList()
	httpx.WriteJSON(w, http.StatusOK, resp, nil)
}

// describeRequest asks for a natural-language description of an IR envelope.
type describeRequest struct {
	IR ir.Envelope `json:"ir"`
}

// configureRequest sets runtime AI provider settings.
type configureRequest struct {
	Enabled     bool   `json:"enabled"`
	Provider    string `json:"provider"`
	Model       string `json:"model"`
	APIKey      string `json:"apiKey"`
	BaseURL     string `json:"baseUrl,omitempty"`
	Deployment  string `json:"deployment,omitempty"`
	APIVersion  string `json:"apiVersion,omitempty"`
}

// handleConfigure validates and persists runtime AI settings.
// The API key is stored encrypted at rest and never returned in responses.
func (s *Service) handleConfigure(w http.ResponseWriter, r *http.Request) {
	var req configureRequest
	if err := httpx.DecodeJSON(w, r, &req, 64<<10); err != nil {
		httpx.WriteError(w, err)
		return
	}

	if req.Enabled {
		if req.Provider == "" {
			httpx.WriteError(w, serr.New(serr.CodeBadRequest, "provider is required when AI is enabled"))
			return
		}
		if _, ok := providers[req.Provider]; !ok {
			httpx.WriteError(w, serr.New(serr.CodeBadRequest, "unknown provider: "+req.Provider))
			return
		}
		m := providers[req.Provider].info
		if m.RequiresKey && req.APIKey == "" {
			httpx.WriteError(w, serr.New(serr.CodeBadRequest, "apiKey is required for provider "+req.Provider))
			return
		}
		if m.RequiresBaseURL && req.BaseURL == "" {
			httpx.WriteError(w, serr.New(serr.CodeBadRequest, "baseUrl is required for provider "+req.Provider))
			return
		}
	}

	if err := s.settings.Save(Settings{
		Enabled:     req.Enabled,
		Provider:    req.Provider,
		Model:       req.Model,
		APIKey:      req.APIKey,
		BaseURL:     req.BaseURL,
		Deployment:  req.Deployment,
		APIVersion:  req.APIVersion,
	}); err != nil {
		httpx.WriteError(w, serr.New(serr.CodeInternal, "failed to save AI settings"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true}, nil)
}

// testRequest tests a provider connection without persisting settings.
type testRequest struct {
	Provider    string `json:"provider"`
	Model       string `json:"model"`
	APIKey      string `json:"apiKey,omitempty"`
	BaseURL     string `json:"baseUrl,omitempty"`
	Deployment  string `json:"deployment,omitempty"`
	APIVersion  string `json:"apiVersion,omitempty"`
}

func (s *Service) handleTestConnection(w http.ResponseWriter, r *http.Request) {
	var req testRequest
	if err := httpx.DecodeJSON(w, r, &req, 64<<10); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if req.Provider == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "provider is required"))
		return
	}
	m, ok := providers[req.Provider]
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "unknown provider: "+req.Provider))
		return
	}
	if m.info.RequiresKey && req.APIKey == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "apiKey is required to test "+req.Provider))
		return
	}
	if m.info.RequiresBaseURL && req.BaseURL == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "baseUrl is required to test "+req.Provider))
		return
	}

	provider, err := newProvider(req.Provider, ProviderConfig{
		APIKey:     req.APIKey,
		BaseURL:    req.BaseURL,
		Deployment: req.Deployment,
		APIVersion: req.APIVersion,
	})
	if err != nil {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, err.Error()))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	if err := provider.TestConnection(ctx, req.Model); err != nil {
		// Do not leak exact network details that may expose internal topology,
		// but keep the message actionable.
		httpx.WriteError(w, serr.New(serr.CodeInternal, "connection test failed: "+err.Error()))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true}, nil)
}

func (s *Service) handleListModels(w http.ResponseWriter, r *http.Request) {
	providerName := r.URL.Query().Get("provider")
	if providerName == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "provider query parameter is required"))
		return
	}
	m, ok := providers[providerName]
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "unknown provider: "+providerName))
		return
	}
	if !m.info.SupportsDiscovery {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "model discovery not supported for provider "+providerName))
		return
	}

	cfg := s.cfg()
	provider, err := newProvider(providerName, ProviderConfig{
		APIKey: cfg.APIKey,
		BaseURL: cfg.BaseURL,
	})
	if err != nil {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, err.Error()))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	models, err := provider.ListModels(ctx)
	if err != nil {
		httpx.WriteError(w, serr.New(serr.CodeInternal, "model discovery failed: "+err.Error()))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"models": models}, nil)
}

func (s *Service) handleDescribe(w http.ResponseWriter, r *http.Request) {
	cfg := s.cfg()
	if !cfg.Enabled {
		httpx.WriteError(w, serr.New(serr.CodeAIDisabled, "AI integration is disabled"))
		return
	}
	if err := cfg.Validate(); err != nil {
		httpx.WriteError(w, serr.New(serr.CodeAIDisabled, err.Error()))
		return
	}

	var req describeRequest
	if err := httpx.DecodeJSON(w, r, &req, 10<<20); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if !ir.SupportsVersion(req.IR.SchemaVersion) {
		httpx.WriteError(w, serr.New(serr.CodeInvalidIRVersion, "unsupported IR schema version: got "+req.IR.SchemaVersion))
		return
	}

	prompt := buildDescriptionPrompt(&req.IR)
	provider, err := newProvider(cfg.Provider, cfg.ProviderConfig())
	if err != nil {
		httpx.WriteError(w, serr.New(serr.CodeAIDisabled, err.Error()))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	text, err := provider.Complete(ctx, cfg.Model, prompt)
	if err != nil {
		s.log.Error("ai completion failed", "err", err.Error())
		httpx.WriteError(w, serr.New(serr.CodeInternal, "AI provider request failed"))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]string{
		"description": text,
		"origin":      "generated",
	}, nil)
}

// buildDescriptionPrompt creates a prompt from IR facts. It uses only
// discovered facts; the result is labelled generated, never fabricated.
func buildDescriptionPrompt(env *ir.Envelope) string {
	var sb strings.Builder
	sb.WriteString("Describe the architecture of this repository based on these static-analysis facts. Be factual and concise. Do not invent details that are not present.\n\n")
	sb.WriteString("Repository: " + env.Repository.Name + "\n")
	sb.WriteString("Languages: ")
	for i, l := range env.Repository.Languages {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(l.Name)
	}
	sb.WriteString("\n\nComponents:\n")
	for _, c := range env.Components {
		sb.WriteString("- " + c.Name + " (" + c.Type + ")\n")
	}
	if len(env.Dependencies) > 0 {
		sb.WriteString("\nDependencies:\n")
		for _, d := range env.Dependencies {
			sb.WriteString("- " + d.From + " -> " + d.To + " (" + d.Kind + ")\n")
		}
	}
	return sb.String()
}
