package httpx

import (
	"net/http"

	serr "github.com/devlens/shared/errors"
)

// HealthCheck reports liveness.
func HealthCheck() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"}, nil)
	})
}

// ReadinessFunc reports readiness.
type ReadinessFunc func() error

// ReadinessCheck returns a handler that calls fn; 503 on failure.
func ReadinessCheck(fn ReadinessFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := fn(); err != nil {
			WriteError(w, serr.New(serr.CodeInternal, "not ready"))
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"}, nil)
	})
}
