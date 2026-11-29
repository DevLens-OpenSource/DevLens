package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/logging"
)

func testLogger() *logging.Logger {
	return logging.New(logging.LevelError)
}

func newTestGateway(t *testing.T) *Gateway {
	t.Helper()
	g := NewGateway(testLogger())
	// Rate-limit disabled for most tests.
	g.rateLimit = 1_000_000
	g.rateWin = time.Minute

	// Backend returns 200 with a body.
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("backend-ok"))
	}))
	t.Cleanup(backend.Close)
	if err := g.AddRoute("/api/v1/test", backend.URL); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestGatewayRoutesToBackend(t *testing.T) {
	g := newTestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test/foo", nil)
	rw := httptest.NewRecorder()
	g.ServeHTTP(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rw.Code)
	}
	if !strings.Contains(rw.Body.String(), "backend-ok") {
		t.Errorf("expected backend body, got %q", rw.Body.String())
	}
}

func TestGatewayUnknownRoute(t *testing.T) {
	g := newTestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/nope", nil)
	rw := httptest.NewRecorder()
	g.ServeHTTP(rw, req)

	if rw.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rw.Code)
	}
}

func TestGatewayRateLimit(t *testing.T) {
	g := newTestGateway(t)
	g.rateLimit = 2
	g.rateWin = time.Minute

	// Two requests pass.
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		rw := httptest.NewRecorder()
		g.ServeHTTP(rw, req)
		if rw.Code != http.StatusOK {
			t.Errorf("request %d: expected 200, got %d", i, rw.Code)
		}
	}

	// Third is rate-limited.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	rw := httptest.NewRecorder()
	g.ServeHTTP(rw, req)
	if rw.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429, got %d", rw.Code)
	}
}

func TestGatewayPreservesCorrelationID(t *testing.T) {
	g := newTestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	req.Header.Set(httpx.HeaderCorrelationID, "test-corr-123")
	rw := httptest.NewRecorder()
	s := httpx.WithCorrelationID(g)
	s.ServeHTTP(rw, req)

	if got := rw.Header().Get(httpx.HeaderCorrelationID); got != "test-corr-123" {
		t.Errorf("expected correlation id %q, got %q", "test-corr-123", got)
	}
}
