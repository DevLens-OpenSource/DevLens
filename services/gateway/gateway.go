package main

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/logging"
)

// Route maps a public path prefix to an internal service base URL.
type Route struct {
	Prefix string
	Target *url.URL
	Proxy  *httputil.ReverseProxy
}

// Gateway routes public API calls to backend microservices.
type Gateway struct {
	routes []Route
	log    *logging.Logger

	// Simple per-IP token bucket rate limiter.
	rateMu    sync.Mutex
	rateLimit int
	rateWin   time.Duration
	rateHits  map[string][]time.Time
}

func newReverseProxy(target *url.URL) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ModifyResponse = nil
	// Bound the per-hop dial/response time to avoid hanging upstreams.
	proxy.Transport = &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: 5 * time.Second,
		}).DialContext,
		ResponseHeaderTimeout: 90 * time.Second,
		IdleConnTimeout:       60 * time.Second,
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		// Map upstream failure to a safe 502/504 response.
		if strings.Contains(err.Error(), "context deadline exceeded") || strings.Contains(err.Error(), "timeout") {
			httpx.WriteError(w, serr.New(serr.CodeInternal, "upstream timed out"))
		} else {
			httpx.WriteError(w, serr.New(serr.CodeInternal, "upstream service unavailable"))
		}
	}
	return proxy
}

func NewGateway(log *logging.Logger) *Gateway {
	g := &Gateway{
		log:      log,
		rateLimit: 60,
		rateWin:   60 * time.Second,
		rateHits: make(map[string][]time.Time),
	}
	return g
}

func (g *Gateway) AddRoute(prefix, target string) error {
	u, err := url.Parse(target)
	if err != nil {
		return err
	}
	g.routes = append(g.routes, Route{
		Prefix: prefix,
		Target: u,
		Proxy:  newReverseProxy(u),
	})
	return nil
}

func (g *Gateway) match(path string) *Route {
	for i := range g.routes {
		if strings.HasPrefix(path, g.routes[i].Prefix) {
			return &g.routes[i]
		}
	}
	return nil
}

// rateLimitAllow enforces a per-IP ceiling using a sliding-window count.
func (g *Gateway) rateLimitAllow(ip string) bool {
	g.rateMu.Lock()
	defer g.rateMu.Unlock()

	now := time.Now()
	windowStart := now.Add(-g.rateWin)
	keep := g.rateHits[ip][:0]
	for _, t := range g.rateHits[ip] {
		if t.After(windowStart) {
			keep = append(keep, t)
		}
	}
	g.rateHits[ip] = keep

	if len(keep) >= g.rateLimit {
		return false
	}
	g.rateHits[ip] = append(g.rateHits[ip], now)
	return true
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Rate limit by client IP.
	ip := clientIP(r)
	if !g.rateLimitAllow(ip) {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", int(g.rateWin.Seconds())))
		httpx.WriteError(w, serr.New(serr.CodeRateLimited, "rate limit exceeded"))
		return
	}

	if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
		return
	}

	route := g.match(r.URL.Path)
	if route == nil {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "no route for path"))
		return
	}

	// Forward the correlation ID to the upstream service so the whole
	// pipeline can be traced to the original client request.
	if r.Header.Get(httpx.HeaderCorrelationID) == "" {
		if id := httpx.CorrelationID(r); id != "" {
			r.Header.Set(httpx.HeaderCorrelationID, id)
		}
	}

	// Preserve the path: proxy to the same path under the target service.
	route.Proxy.ServeHTTP(w, r)
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	// Fall back to remote address without port.
	host := r.RemoteAddr
	if i := strings.LastIndex(host, ":"); i >= 0 {
		host = host[:i]
	}
	return host
}
