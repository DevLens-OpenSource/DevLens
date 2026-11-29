package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/devlens/shared/logging"
)

// TestGatewayContract verifies that the gateway exposes the public routes
// documented in docs/openapi/gateway.yaml.
func TestGatewayContract(t *testing.T) {
	log := logging.New(logging.LevelInfo)
	g := NewGateway(log)
	g.rateLimit = 1_000_000 // disable rate limiting for the contract test

	// Use a stub upstream so routing is verified without a live compose stack.
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"ok":true}}`))
	}))
	t.Cleanup(stub.Close)

	_ = g.AddRoute("/api/v1/jobs", stub.URL)
	_ = g.AddRoute("/api/v1/graphs", stub.URL)
	_ = g.AddRoute("/api/v1/reports", stub.URL)
	_ = g.AddRoute("/api/v1/ai", stub.URL)
	_ = g.AddRoute("/api/v1/infrawise", stub.URL)
	_ = g.AddRoute("/api/v1/shipcheck", stub.URL)

	routes := []struct {
		path   string
		method string
	}{
		{"/healthz", http.MethodGet},
		{"/readyz", http.MethodGet},
		{"/api/v1/jobs", http.MethodGet},
		{"/api/v1/ai/status", http.MethodGet},
		{"/api/v1/infrawise/x", http.MethodGet},
		{"/api/v1/shipcheck/x", http.MethodGet},
	}

	for _, tc := range routes {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			g.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s %s returned %d, want 200", tc.method, tc.path, rec.Code)
			}
			if tc.path == "/healthz" || tc.path == "/readyz" {
				var body map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("health body not JSON: %v", err)
				}
				return
			}
			var env struct {
				Data any `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
				t.Fatalf("response not envelope JSON: %v", err)
			}
		})
	}
}
