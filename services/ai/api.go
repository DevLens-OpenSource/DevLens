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
	Enabled   bool     `json:"enabled"`
	Provider  string   `json:"provider,omitempty"`
	Model     string   `json:"model,omitempty"`
	Providers []string `json:"providers"`
}

func (s *Service) handleStatus(w http.ResponseWriter, r *http.Request) {
	cfg := s.cfg()
	resp := statusResponse{Enabled: cfg.Enabled}
	if cfg.Enabled {
		resp.Provider = cfg.Provider
		resp.Model = cfg.Model
	}
	// The provider list is always advertised so the UI can offer choices
	// even before AI is enabled.
	resp.Providers = providersList()
	httpx.WriteJSON(w, http.StatusOK, resp, nil)
}

// describeRequest asks for a natural-language description of an IR envelope.
type describeRequest struct {
	IR ir.Envelope `json:"ir"`
}

// configureRequest sets runtime AI provider settings.
type configureRequest struct {
	Enabled  bool   `json:"enabled"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	APIKey   string `json:"apiKey"`
}

// handleConfigure validates and persists runtime AI settings.
// The API key is stored in memory only and never returned in responses.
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
		if req.APIKey == "" {
			httpx.WriteError(w, serr.New(serr.CodeBadRequest, "apiKey is required when AI is enabled"))
			return
		}
		if _, ok := providers[req.Provider]; !ok {
			httpx.WriteError(w, serr.New(serr.CodeBadRequest, "unknown provider: "+req.Provider))
			return
		}
	}

	if err := s.settings.Save(Settings{
		Enabled:  req.Enabled,
		Provider: req.Provider,
		Model:    req.Model,
		APIKey:   req.APIKey,
	}); err != nil {
		httpx.WriteError(w, serr.New(serr.CodeInternal, "failed to save AI settings"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true}, nil)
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
	provider := providers[cfg.Provider](cfg.APIKey)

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
