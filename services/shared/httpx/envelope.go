// Package httpx provides HTTP helpers shared by all services.
package httpx

import (
	"encoding/json"
	"net/http"

	serr "github.com/devlens/shared/errors"
)

// Envelope is the uniform API response wrapper.
type Envelope struct {
	Data any        `json:"data,omitempty"`
	Meta *Meta      `json:"meta,omitempty"`
}

type Meta struct {
	CorrelationID string `json:"correlationId,omitempty"`
	Pagination     *Page  `json:"pagination,omitempty"`
}

type Page struct {
	Limit int `json:"limit"`
	Count int `json:"count"`
	Total int `json:"total,omitempty"`
}

// WriteJSON writes an envelope with the given status.
func WriteJSON(w http.ResponseWriter, status int, data any, meta *Meta) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(Envelope{Data: data, Meta: meta}); err != nil {
		// Response already started; nothing we can do beyond logging upstream.
		return
	}
}

// WriteError writes a safe error envelope.
func WriteError(w http.ResponseWriter, err error) {
	e, ok := err.(*serr.Error)
	if !ok {
		e = serr.New(serr.CodeInternal, "internal error")
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(e.Code.HTTPStatus())
	_ = json.NewEncoder(w).Encode(e)
}

// DecodeJSON decodes a request body with a size cap. The response writer is
// required so the net/http server can enforce the limit and emit 413.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return serr.Wrap(serr.CodeBadRequest, "invalid JSON body", err)
	}
	return nil
}
