package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/logging"
)

// App wires the orchestrator's dependencies.
type App struct {
	store    JobStore
	pipeline *Pipeline
	log      *logging.Logger
}

type createJobRequest struct {
	Source SourceRef   `json:"source"`
	Mode   AnalyzeMode `json:"mode,omitempty"`
}

func newJobID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "job-unknown"
	}
	return "job-" + hex.EncodeToString(b)
}

func (a *App) handleCreateJob(w http.ResponseWriter, r *http.Request) {
	var req createJobRequest
	if err := httpx.DecodeJSON(w, r, &req, 1<<20); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if req.Source.URL == "" && req.Source.LocalPath == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "source.url or source.localPath is required"))
		return
	}

	mode := req.Mode
	if mode == "" {
		mode = ModeFull
	}
	switch mode {
	case ModeFull, ModeRepoMap, ModeInfraWise, ModeShipCheck:
	default:
		mode = ModeFull
	}

	job := NewJobMode(newJobID(), req.Source, mode)
	if err := a.store.Create(job); err != nil {
		httpx.WriteError(w, serr.New(serr.CodeInternal, "failed to create job"))
		return
	}

	// Kick off the pipeline asynchronously with a detached context.
	// The request context is cancelled when the handler returns, so use a
	// fresh context with its own timeout for the background work. We carry
	// the incoming correlation ID into the detached context so the whole
	// pipeline can be traced to the original request.
	corrID := httpx.CorrelationID(r)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		if corrID != "" {
			ctx = context.WithValue(ctx, httpx.CorrelationIDKey, corrID)
		}
		a.pipeline.run(ctx, job)
		_ = a.store.Update(job)
	}()

	httpx.WriteJSON(w, http.StatusAccepted, job, nil)
}

func (a *App) handleGetJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	job, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "job not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, job, nil)
}

func (a *App) handleListJobs(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, a.store.List(), nil)
}
