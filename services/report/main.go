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
	app := &App{store: store, log: log}

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", httpx.HealthCheck())
	mux.Handle("GET /readyz", httpx.ReadinessCheck(func() error { return nil }))
	mux.HandleFunc("POST /api/v1/reports", app.handleCreateReport)
	mux.HandleFunc("GET /api/v1/reports/{id}", app.handleGetReport)
	mux.HandleFunc("GET /api/v1/reports/{id}/download", app.handleDownload)

	port := ":" + config.Get("PORT", "8085")
	log.Info("report service listening", "port", port)
	stack := httpx.WithRecovery(log)(httpx.WithAccessLog(log)(httpx.WithCorrelationID(mux)))
	if err := http.ListenAndServe(port, stack); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
