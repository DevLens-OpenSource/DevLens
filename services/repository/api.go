package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
)

// App holds service dependencies.
type App struct {
	acquirer   *Acquirer
	limits     Limits
	store      *SourceStore
	allowLocal bool
}

type acquireRequest struct {
	URL       string `json:"url"`
	LocalPath string `json:"localPath,omitempty"`
}

// SourceResponse is the public representation of an acquired source.
// It deliberately exposes no internal filesystem paths.
type SourceResponse struct {
	SourceID   string `json:"sourceId"`
	URL        string `json:"url"`
	FileCount  int    `json:"fileCount"`
	DirsCount  int    `json:"dirsCount"`
	BytesTotal int64  `json:"bytesTotal"`
	Truncated  bool   `json:"truncated"`
}

func (a *App) handleAcquire(w http.ResponseWriter, r *http.Request) {
	var req acquireRequest
	if err := httpx.DecodeJSON(w, r, &req, 1<<20); err != nil {
		httpx.WriteError(w, err)
		return
	}

	var dir string
	var dispURL string
	var err error
	switch {
	case req.LocalPath != "":
		if !a.allowLocal {
			httpx.WriteError(w, serr.New(serr.CodeForbidden, "local path acquisition is disabled"))
			return
		}
		dir, err = a.acquirer.AcquireLocal(req.LocalPath)
		dispURL = "local:" + req.LocalPath
	case strings.TrimSpace(req.URL) != "":
		dir, err = a.acquirer.Acquire(r.Context(), req.URL, 1)
		dispURL = req.URL
	default:
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "url or localPath is required"))
		return
	}
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	result, err := Scan(dir, a.limits, nil)
	if err != nil {
		a.acquirer.Cleanup(dir)
		httpx.WriteError(w, err)
		return
	}

	sourceID := a.store.Save(dir, dispURL, result)
	resp := SourceResponse{
		SourceID:   sourceID,
		URL:        dispURL,
		FileCount:  len(result.Files),
		DirsCount:  result.Dirs,
		BytesTotal: result.BytesTotal,
		Truncated:  result.Truncated,
	}
	httpx.WriteJSON(w, http.StatusAccepted, resp, nil)
}

func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "sourceId is required"))
		return
	}
	rec, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "source not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, SourceResponse{
		SourceID:   rec.ID,
		URL:        rec.URL,
		FileCount:  len(rec.Scan.Files),
		DirsCount:  rec.Scan.Dirs,
		BytesTotal: rec.Scan.BytesTotal,
		Truncated:  rec.Scan.Truncated,
	}, nil)
}

func (a *App) handleManifest(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "sourceId is required"))
		return
	}
	rec, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "source not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"sourceId": rec.ID,
		"files":     rec.Scan.Files,
		"rootDir":  "", // Never expose internal paths.
	}, nil)
}

func (a *App) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "sourceId is required"))
		return
	}
	rec, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "source not found"))
		return
	}
	a.acquirer.Cleanup(rec.Dir)
	a.store.Delete(id)
	httpx.WriteJSON(w, http.StatusNoContent, nil, nil)
}

// SourceStore keeps track of acquired sources in a temp map.
// In production this would be a database.
type SourceStore struct {
	mu    sync.Mutex
	next  int
	srcs  map[string]*SourceRecord
}

type SourceRecord struct {
	ID   string
	Dir  string
	URL  string
	Scan *ScanResult
}

func NewSourceStore() *SourceStore {
	return &SourceStore{srcs: make(map[string]*SourceRecord)}
}

func (s *SourceStore) Save(dir, url string, scan *ScanResult) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	id := "src-" + fmt.Sprintf("%04d", s.next)
	s.srcs[id] = &SourceRecord{ID: id, Dir: dir, URL: url, Scan: scan}
	return id
}

func (s *SourceStore) Get(id string) (*SourceRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.srcs[id]
	return rec, ok
}

func (s *SourceStore) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.srcs, id)
}
