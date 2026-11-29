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

	cfg := LoadConfig()
	if cfg.Enabled {
		if err := cfg.Validate(); err != nil {
			log.Error("invalid AI configuration", "err", err.Error())
			os.Exit(1)
		}
		log.Info("AI integration enabled", "provider", cfg.Provider, "model", cfg.Model)
	} else {
		log.Info("AI integration disabled")
	}

	secretKey := os.Getenv("DEVLENS_SECRET_KEY")
	if secretKey == "" {
		log.Info("DEVLENS_SECRET_KEY not set; an automatic encryption key will be generated and persisted")
	}
	settings, err := NewPGSettingsStore(db.FromEnv(), secretKey)
	if err != nil {
		log.Error("failed to connect to postgres", "err", err.Error())
		os.Exit(1)
	}
	svc := NewService(settings, log)

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", httpx.HealthCheck())
	mux.Handle("GET /readyz", httpx.ReadinessCheck(settings.Ready))
	mux.HandleFunc("GET /api/v1/ai/status", svc.handleStatus)
	mux.HandleFunc("POST /api/v1/ai/describe", svc.handleDescribe)
	mux.HandleFunc("POST /api/v1/ai/configure", svc.handleConfigure)
	mux.HandleFunc("POST /api/v1/ai/test", svc.handleTestConnection)
	mux.HandleFunc("GET /api/v1/ai/models", svc.handleListModels)

	port := ":" + config.Get("PORT", "8086")
	log.Info("ai service listening", "port", port)
	stack := httpx.WithRecovery(log)(httpx.WithCorrelationID(httpx.WithAccessLog(log)(mux)))
	if err := http.ListenAndServe(port, stack); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
