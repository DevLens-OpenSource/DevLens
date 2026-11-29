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

	store, err := NewPGReportStore(db.FromEnv())
	if err != nil {
		log.Error("failed to connect to postgres", "err", err.Error())
		os.Exit(1)
	}
	app := &App{store: store, repoBase: config.Get("REPOSITORY_URL", "http://repository:8081"), log: log}

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", httpx.HealthCheck())
	mux.Handle("GET /readyz", httpx.ReadinessCheck(store.Ready))
	mux.HandleFunc("POST /api/v1/shipcheck/analyze", app.handleAnalyze)
	mux.HandleFunc("GET /api/v1/shipcheck/{id}", app.handleGetReport)
	mux.HandleFunc("GET /api/v1/shipcheck/{id}/findings", app.handleGetFindings)
	mux.HandleFunc("GET /api/v1/shipcheck/{id}/assessment", app.handleGetAssessment)
	mux.HandleFunc("GET /api/v1/shipcheck/{id}/export", app.handleExport)
	mux.HandleFunc("POST /api/v1/shipcheck/{id}/suppress", app.handleSuppress)

	port := ":" + config.Get("PORT", "8088")
	log.Info("shipcheck service listening", "port", port)
	stack := httpx.WithRecovery(log)(httpx.WithCorrelationID(httpx.WithAccessLog(log)(mux)))
	if err := http.ListenAndServe(port, stack); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
