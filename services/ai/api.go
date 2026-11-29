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
	cfg Config
	log *logging.Logger
}

func NewService(cfg Config, log *logging.Logger) *Service {
	return &Service{cfg: cfg, log: log}
}

// statusResponse tells the client what AI capabilities are available.
// It never includes the API key.
type statusResponse struct {
	Enabled  bool   `json:"enabled"`
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
}

func (s *Service) handleStatus(w http.ResponseWriter, r *http.Request) {
	resp := statusResponse{Enabled: s.cfg.Enabled}
	if s.cfg.Enabled {
		resp.Provider = s.cfg.Provider
		resp.Model = s.cfg.Model
	}
	httpx.WriteJSON(w, http.StatusOK, resp, nil)
}

// describeRequest asks for a natural-language description of an IR envelope.
type describeRequest struct {
	IR ir.Envelope `json:"ir"`
}

func (s *Service) handleDescribe(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.Enabled {
		httpx.WriteError(w, serr.New(serr.CodeAIDisabled, "AI integration is disabled"))
		return
	}
	if err := s.cfg.Validate(); err != nil {
		httpx.WriteError(w, serr.New(serr.CodeAIDisabled, err.Error()))
		return
	}

	var req describeRequest
	if err := httpx.DecodeJSON(w, r, &req, 10<<20); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if req.IR.SchemaVersion != ir.SchemaVersion {
		httpx.WriteError(w, serr.New(serr.CodeInvalidIRVersion, "IR schema version mismatch"))
		return
	}

	prompt := buildDescriptionPrompt(&req.IR)
	provider := providers[s.cfg.Provider](s.cfg.APIKey)

	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	text, err := provider.Complete(ctx, s.cfg.Model, prompt)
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
