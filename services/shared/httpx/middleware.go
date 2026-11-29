package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/logging"
)

// CtxKey is a context key type.
type CtxKey string

// CorrelationIDKey is the context key for the correlation ID.
const CorrelationIDKey CtxKey = "correlation_id"

// HeaderCorrelationID is the header name.
const HeaderCorrelationID = "X-Correlation-Id"

// NewCorrelationID returns a random 16-byte hex id.
func NewCorrelationID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "0000000000000000"
	}
	return hex.EncodeToString(b)
}

// CorrelationID extracts the correlation ID from a request context.
func CorrelationID(r *http.Request) string {
	if v, ok := r.Context().Value(CorrelationIDKey).(string); ok {
		return v
	}
	return ""
}

// WithCorrelationID injects a correlation ID from the header or generates one.
func WithCorrelationID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(HeaderCorrelationID)
		if id == "" {
			id = NewCorrelationID()
		}
		w.Header().Set(HeaderCorrelationID, id)
		next.ServeHTTP(w, r.WithContext(withCorrelationID(r.Context(), id)))
	})
}

// WithRecovery converts panics into 500 responses and logs them.
func WithRecovery(log *logging.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Error("panic recovered", "panic", rec, "path", r.URL.Path)
					WriteError(w, serr.New(serr.CodeInternal, "internal error"))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// WithAccessLog logs each request.
func WithAccessLog(log *logging.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := &statusWriter{ResponseWriter: w, status: 200}
			next.ServeHTTP(rw, r)
			log.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rw.status,
				"duration_ms", time.Since(start).Milliseconds(),
				"correlation_id", CorrelationID(r),
			)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func withCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, CorrelationIDKey, id)
}

// WithCORS sets permissive CORS headers for browser clients accessing the API
// from a different origin (e.g. the Vite dev server or a separate SPA host).
func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Correlation-Id")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// CorrelationTransport is an http.RoundTripper that injects the correlation
// ID from the outgoing request context into the X-Correlation-Id header.
// It is used on outbound service-to-service calls so a single analysis job
// can be traced across the whole pipeline. The header is only set if the
// caller did not already provide one.
type CorrelationTransport struct {
	Base http.RoundTripper
}

func (t *CorrelationTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Header.Get(HeaderCorrelationID) == "" {
		if id := correlationIDFromContext(req.Context()); id != "" {
			req.Header.Set(HeaderCorrelationID, id)
		}
	}
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}

func correlationIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(CorrelationIDKey).(string); ok {
		return v
	}
	return ""
}

// NewClient returns an http.Client with the correlation-propagating transport.
// Timeout can be zero for no timeout; callers set their own per-request or
// client-level timeout as needed.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: &CorrelationTransport{},
	}
}
