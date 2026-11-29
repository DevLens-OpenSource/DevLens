package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
)

// handleReadFile serves a single repository file's content by relative path.
// It is an internal endpoint used by the code analysis service.
// Security: the requested path must resolve inside the source's clone dir
// and must not be a symlink escape. Response is capped at a configured max.
func (a *App) handleReadFile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rel := r.URL.Query().Get("path")
	if id == "" || rel == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "sourceId and path are required"))
		return
	}

	rec, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "source not found"))
		return
	}

	// Normalize and contain the path within the clone dir.
	clean := filepath.Clean(rel)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) || filepath.IsAbs(clean) {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "path escapes source root"))
		return
	}

	full := filepath.Join(rec.Dir, clean)
	if !isWithinRoot(rec.Dir, full) {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "path escapes source root"))
		return
	}

	f, err := os.Open(full)
	if err != nil {
		if os.IsNotExist(err) {
			httpx.WriteError(w, serr.New(serr.CodeNotFound, "file not found"))
		} else {
			httpx.WriteError(w, serr.Wrap(serr.CodeInternal, "failed to open file", err))
		}
		return
	}
	defer f.Close()

	// Cap response size to avoid memory exhaustion from a huge file.
	maxBytes := int64(a.limits.MaxFileSize)
	if maxBytes <= 0 {
		maxBytes = 5 << 20
	}
	limited := io.LimitReader(f, maxBytes)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, limited); err != nil {
		// Response already started; nothing else to do.
		return
	}
}
