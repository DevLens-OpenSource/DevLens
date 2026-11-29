package main

import (
	"net/http"
	"os"

	"github.com/devlens/shared/config"
	"github.com/devlens/shared/db"
	"github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/ir"
	"github.com/devlens/shared/logging"
)

func main() {
	level := logging.ParseLevel(config.Get("LOG_LEVEL", "info"))
	log := logging.New(level)

	store, err := NewPGGraphStore(db.FromEnv())
	if err != nil {
		log.Error("failed to connect to postgres", "err", err.Error())
		os.Exit(1)
	}
	app := &App{store: store, log: log}

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", httpx.HealthCheck())
	mux.Handle("GET /readyz", httpx.ReadinessCheck(func() error { return nil }))
	mux.HandleFunc("POST /api/v1/graphs", app.handleBuildGraph)
	mux.HandleFunc("GET /api/v1/graphs/{id}", app.handleGetGraph)
	mux.HandleFunc("GET /api/v1/graphs/{id}/nodes/{nodeId}", app.handleGetNode)

	port := ":" + config.Get("PORT", "8084")
	log.Info("graph service listening", "port", port)
	stack := httpx.WithRecovery(log)(httpx.WithCorrelationID(httpx.WithAccessLog(log)(mux)))
	if err := http.ListenAndServe(port, stack); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}

// handleBuildGraph accepts an IR envelope and returns a built graph.
func (a *App) handleBuildGraph(w http.ResponseWriter, r *http.Request) {
	var env ir.Envelope
	if err := httpx.DecodeJSON(w, r, &env, 50<<20); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if env.SchemaVersion != ir.SchemaVersion {
		httpx.WriteError(w, errors.New(errors.CodeInvalidIRVersion, "IR schema version mismatch: got "+env.SchemaVersion))
		return
	}

	graphID := "graph-" + env.IRID
	g := BuildGraph(&env, graphID)
	if err := a.store.Save(g); err != nil {
		httpx.WriteError(w, errors.New(errors.CodeInternal, "failed to save graph"))
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"graphId": g.ID,
		"nodes":   g.Nodes,
		"edges":   g.Edges,
	}, nil)
}
