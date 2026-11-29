package main

import (
	"net/http"
	"os"

	"github.com/devlens/shared/config"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/logging"
)

func main() {
	level := logging.ParseLevel(config.Get("LOG_LEVEL", "info"))
	log := logging.New(level)

	rootDir := config.Get("REPOSITORY_ROOT", "/data/repos")
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		log.Error("failed to create root dir", "err", err)
		os.Exit(1)
	}

	acquirer := NewAcquirer(rootDir, log)
	store := NewSourceStore()

	app := &App{
		acquirer:   acquirer,
		store:      store,
		allowLocal: config.GetBool("REPOSITORY_ALLOW_LOCAL", false),
		limits: Limits{
			MaxFiles:    int64(config.GetInt("REPO_MAX_FILES", 50000)),
			MaxBytes:    int64(config.GetInt("REPO_MAX_BYTES", 1<<30)),
			MaxFileSize: int64(config.GetInt("REPO_MAX_FILE_BYTES", 5<<20)),
			MaxDepth:    config.GetInt("REPO_MAX_DEPTH", 0),
		},
	}

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", httpx.HealthCheck())
	mux.Handle("GET /readyz", httpx.ReadinessCheck(func() error { return nil }))
	mux.HandleFunc("POST /api/v1/acquire", app.handleAcquire)
	mux.HandleFunc("GET /api/v1/sources/{id}", app.handleStatus)
	mux.HandleFunc("GET /api/v1/sources/{id}/manifest", app.handleManifest)
	mux.HandleFunc("GET /api/v1/sources/{id}/file", app.handleReadFile)
	mux.HandleFunc("DELETE /api/v1/sources/{id}", app.handleDelete)

	port := ":" + config.Get("PORT", "8081")
	log.Info("repository service listening", "port", port)
	stack := httpx.WithRecovery(log)(httpx.WithAccessLog(log)(httpx.WithCorrelationID(mux)))
	if err := http.ListenAndServe(port, stack); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
