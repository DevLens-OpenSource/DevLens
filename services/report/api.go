package main

import (
	"net/http"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/ir"
	"github.com/devlens/shared/logging"
)

// App wires report service dependencies.
type App struct {
	store ReportStore
	log   *logging.Logger
}

// createReportRequest asks for a report from an IR envelope.
type createReportRequest struct {
	IR     ir.Envelope `json:"ir"`
	Format string       `json:"format"` // json|markdown
}

func (a *App) handleCreateReport(w http.ResponseWriter, r *http.Request) {
	var req createReportRequest
	if err := httpx.DecodeJSON(w, r, &req, 50<<20); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if !ir.SupportsVersion(req.IR.SchemaVersion) {
		httpx.WriteError(w, serr.New(serr.CodeInvalidIRVersion, "unsupported IR schema version: got "+req.IR.SchemaVersion))
		return
	}
	if req.Format == "" {
		req.Format = "json"
	}
	if req.Format != "json" && req.Format != "markdown" {
		httpx.WriteError(w, serr.New(serr.CodeBadRequest, "format must be json or markdown"))
		return
	}

	var content string
	var err error
	if req.Format == "markdown" {
		content, err = GenerateMarkdown(&req.IR)
	} else {
		content, err = GenerateJSON(&req.IR)
	}
	if err != nil {
		httpx.WriteError(w, serr.Wrap(serr.CodeInternal, "failed to generate report", err))
		return
	}

	id := "report-" + req.IR.IRID
	report := &Report{ID: id, Format: req.Format, Content: content}
	if err := a.store.Save(report); err != nil {
		httpx.WriteError(w, serr.New(serr.CodeInternal, "failed to save report"))
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, report, nil)
}

func (a *App) handleGetReport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	report, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "report not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, report, nil)
}

func (a *App) handleDownload(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	report, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "report not found"))
		return
	}

	ext := "application/json"
	if report.Format == "markdown" {
		ext = "text/markdown; charset=utf-8"
	}
	w.Header().Set("Content-Type", ext)
	w.Header().Set("Content-Disposition", "attachment; filename=devlens-report."+report.Format)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(report.Content))
}
