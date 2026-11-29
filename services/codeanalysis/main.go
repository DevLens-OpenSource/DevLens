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

	svc := NewService(config.Get("REPOSITORY_URL", "http://repository:8081"), log)

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", httpx.HealthCheck())
	mux.Handle("GET /readyz", httpx.ReadinessCheck(func() error { return nil }))
	mux.HandleFunc("POST /api/v1/analysis/discover", svc.handleDiscover)

	port := ":" + config.Get("PORT", "8083")
	log.Info("code analysis service listening", "port", port)
	stack := httpx.WithRecovery(log)(httpx.WithCorrelationID(httpx.WithAccessLog(log)(mux)))
	if err := http.ListenAndServe(port, stack); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
