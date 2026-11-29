package main

import (
	"net/http"
	"os"

	"github.com/devlens/shared/config"
	"github.com/devlens/shared/db"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/logging"
)

func main() {
	level := logging.ParseLevel(config.Get("LOG_LEVEL", "info"))
	log := logging.New(level)

	cfg := db.FromEnv()
	store, err := NewPGJobStore(cfg)
	if err != nil {
		log.Error("failed to connect to postgres", "err", err.Error())
		os.Exit(1)
	}
	pipeline := NewPipeline(
		config.Get("REPOSITORY_URL", "http://repository:8081"),
		config.Get("CODE_ANALYSIS_URL", "http://codeanalysis:8083"),
		config.Get("GRAPH_URL", "http://graph:8084"),
		config.Get("REPORT_URL", "http://report:8085"),
		config.Get("INFRAWISE_URL", "http://infrawise:8087"),
		config.Get("SHIPCHECK_URL", "http://shipcheck:8088"),
		log,
	)
	app := &App{store: store, pipeline: pipeline, log: log}

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", httpx.HealthCheck())
	mux.Handle("GET /readyz", httpx.ReadinessCheck(store.Ready))
	mux.HandleFunc("POST /api/v1/jobs", app.handleCreateJob)
	mux.HandleFunc("GET /api/v1/jobs/{id}", app.handleGetJob)
	mux.HandleFunc("GET /api/v1/jobs", app.handleListJobs)

	port := ":" + config.Get("PORT", "8082")
	log.Info("orchestrator listening", "port", port)
	stack := httpx.WithRecovery(log)(httpx.WithCorrelationID(httpx.WithAccessLog(log)(mux)))
	if err := http.ListenAndServe(port, stack); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
