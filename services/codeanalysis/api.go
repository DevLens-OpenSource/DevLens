package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/ir"
	"github.com/devlens/shared/logging"
)

// Service is the code analysis HTTP service.
type Service struct {
	repoBase string
	client   *http.Client
	log      *logging.Logger
}

func NewService(repoBase string, log *logging.Logger) *Service {
	return &Service{
		repoBase: repoBase,
		client:   &http.Client{Timeout: 90 * time.Second},
		log:      log,
	}
}

// discoverRequest asks to analyse a specific acquired source.
type discoverRequest struct {
	SourceID string `json:"sourceId"`
	URL      string `json:"url,omitempty"`
}

// manifestFile mirrors the repository service's FileEntry.
type manifestFile struct {
	Path string `json:"path"`
	SizeBytes int64 `json:"sizeBytes"`
	Symlink bool `json:"symlink"`
}

// languageStat aggregates file counts per language.
type languageStat struct {
	Language string `json:"language"`
	FileCount int `json:"fileCount"`
}

// discoverResult is what a discovery step produces.
type discoverResult struct {
	SourceID string `json:"sourceId"`
	Languages []languageStat `json:"languages"`
	FileCount int `json:"fileCount"`
	BytesTotal int64 `json:"bytesTotal"`
	Unsupported []string `json:"unsupported,omitempty"`
	IR       *ir.Envelope `json:"ir,omitempty"`
}

func (s *Service) handleDiscover(w http.ResponseWriter, r *http.Request) {
	var req discoverRequest
	if err := httpx.DecodeJSON(w, r, &req, 1<<20); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if req.SourceID == "" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "sourceId is required"))
		return
	}

	// Fetch manifest from repository service.
	url := fmt.Sprintf("%s/api/v1/sources/%s/manifest", s.repoBase, req.SourceID)
	resp, err := s.client.Get(url)
	if err != nil {
		httpx.WriteError(w, serr.Wrap(serr.CodeInternal, "repository service unreachable", err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		httpx.WriteError(w, serr.New(serr.CodeInternal, "repository service returned "+resp.Status))
		return
	}

	var env struct {
		Data struct {
			Files []manifestFile `json:"files"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		httpx.WriteError(w, serr.Wrap(serr.CodeInternal, "bad repository manifest response", err))
		return
	}

	paths := make([]string, 0, len(env.Data.Files))
	var bytesTotal int64
	var unsupported []string
	for _, f := range env.Data.Files {
		if f.Symlink {
			continue
		}
		bytesTotal += f.SizeBytes
		lang := detectLanguage(f.Path)
		if lang == "" {
			unsupported = append(unsupported, f.Path)
		} else {
			paths = append(paths, f.Path)
		}
	}

	counts := detectLanguages(paths)
	langs := make([]languageStat, 0, len(counts))
	for name, n := range counts {
		langs = append(langs, languageStat{Language: name, FileCount: n})
	}

	// Run analyzers over the repository files to extract components,
	// dependencies, API endpoints, and infrastructure. The Reader fetches
	// file content from the Repository Service (which enforces containment).
	reader := NewRepoReader(s.repoBase, req.SourceID)
	analysis := s.runAnalyzers(r.Context(), reader, env.Data.Files)

	// Build the IR envelope; enrich it with analyzer findings.
	total := 0
	for _, n := range counts {
		total += n
	}
	irEnv := ir.NewEnvelope("ir-"+req.SourceID, ir.Source{Type: "github", Location: req.URL})
	irEnv.Repository.Name = repoNameFromURL(req.URL)
	irEnv.Repository.URL = req.URL
	irEnv.Repository.FilesTotal = len(env.Data.Files)
	irEnv.Repository.BytesTotal = bytesTotal
	irEnv.Repository.Languages = []ir.Language{}
	for _, l := range langs {
		irEnv.Repository.Languages = append(irEnv.Repository.Languages, ir.Language{Name: l.Language, Percentage: 100 * float64(l.FileCount) / float64(total)})
	}
	irEnv.Components = analysis.Components
	irEnv.Dependencies = analysis.Dependencies
	irEnv.APIEndpoints = analysis.APIEndpoints
	irEnv.Infra = analysis.Infra
	irEnv.InfraResources = analysis.InfraResources
	irEnv.Unsupported = analysis.Unsupported

	httpx.WriteJSON(w, http.StatusOK, discoverResult{
		SourceID: req.SourceID,
		Languages: langs,
		FileCount: len(env.Data.Files),
		BytesTotal: bytesTotal,
		Unsupported: unsupported,
		IR:       irEnv,
	}, nil)
}
