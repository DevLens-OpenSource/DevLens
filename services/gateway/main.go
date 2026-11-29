package main

import (
	"net/http"
	"os"
	"time"

	"github.com/devlens/shared/config"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/logging"
)

func main() {
	level := logging.ParseLevel(config.Get("LOG_LEVEL", "info"))
	log := logging.New(level)

	g := NewGateway(log)
	g.rateLimit = config.GetInt("GATEWAY_RATE_LIMIT", 60)
	g.rateWin = time.Duration(config.GetInt("GATEWAY_RATE_WINDOW_SECONDS", 60)) * time.Second

	// Map public prefixes to internal services.
	routes := []struct{ prefix, target string }{
		{"/api/v1/jobs", config.Get("ORCHESTRATOR_URL", "http://orchestrator:8082")},
		{"/api/v1/acquire", config.Get("REPOSITORY_URL", "http://repository:8081")},
		{"/api/v1/sources", config.Get("REPOSITORY_URL", "http://repository:8081")},
		{"/api/v1/graphs", config.Get("GRAPH_URL", "http://graph:8084")},
		{"/api/v1/reports", config.Get("REPORT_URL", "http://report:8085")},
		{"/api/v1/ai", config.Get("AI_URL", "http://ai:8086")},
		{"/api/v1/infrawise", config.Get("INFRAWISE_URL", "http://infrawise:8087")},
		{"/api/v1/shipcheck", config.Get("SHIPCHECK_URL", "http://shipcheck:8088")},
	}
	for _, r := range routes {
		if err := g.AddRoute(r.prefix, r.target); err != nil {
			log.Error("failed to add route", "prefix", r.prefix, "err", err)
			os.Exit(1)
		}
	}

	stack := httpx.WithRecovery(log)(httpx.WithCorrelationID(httpx.WithCORS(httpx.WithAccessLog(log)(g))))

	port := ":" + config.Get("PORT", "8080")
	log.Info("gateway listening", "port", port)
	if err := http.ListenAndServe(port, stack); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
