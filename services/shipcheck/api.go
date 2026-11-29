package main

import (
	"context"
	"net/http"
	"strings"

	"github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/ir"
	"github.com/devlens/shared/logging"

	"github.com/devlens/shipcheck/assessment"
	"github.com/devlens/shipcheck/deps"
	"github.com/devlens/shipcheck/findings"
	"github.com/devlens/shipcheck/report"
	"github.com/devlens/shipcheck/rules"

	// Blank imports register each rule category via init(). Without these,
	// Go never runs those packages' init() and the rules never register.
	_ "github.com/devlens/shipcheck/rules/deployment"
	_ "github.com/devlens/shipcheck/rules/operations"
	_ "github.com/devlens/shipcheck/rules/reliability"
	_ "github.com/devlens/shipcheck/rules/security"
	_ "github.com/devlens/shipcheck/rules/testing"
)

// App wires the ShipCheck service.
type App struct {
	store    ReportStore
	repoBase string
	log      *logging.Logger
}

// analyzeRequest carries an IR envelope for ShipCheck analysis.
type analyzeRequest struct {
	IR    ir.Envelope `json:"ir"`
	JobID string       `json:"jobId,omitempty"`
	SourceID string   `json:"sourceId,omitempty"`
}

// analyzeResult is the outcome of a ShipCheck run.
type analyzeResult struct {
	ReportID  string            `json:"reportId"`
	Assessment assessment.Report   `json:"assessment"`
	Checks    []findings.Check   `json:"checks"`
	Warnings  []string           `json:"warnings,omitempty"`
}

func (a *App) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	var req analyzeRequest
	if err := httpx.DecodeJSON(w, r, &req, 50<<20); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if !ir.SupportsVersion(req.IR.SchemaVersion) {
		httpx.WriteError(w, errors.New(errors.CodeInvalidIRVersion, "unsupported IR schema version: got "+req.IR.SchemaVersion))
		return
	}

	var reader rules.FileReader
	if req.SourceID != "" {
		reader = NewRepoReader(a.repoBase, req.SourceID)
	}
	res := a.analyze(r.Context(), &req.IR, req.JobID, reader)
	if err := a.store.Save(res); err != nil {
		a.log.Error("failed to persist shipcheck report", "err", err.Error())
		res.Warnings = append(res.Warnings, "report could not be persisted")
	}
	// Never return findings that leak secrets; findings already redact values.
	httpx.WriteJSON(w, http.StatusOK, res, nil)
}

// analyze runs all registered rules plus dependency intelligence over an IR.
func (a *App) analyze(ctx context.Context, env *ir.Envelope, jobID string, reader rules.FileReader) *analyzeResult {
	res := &analyzeResult{ReportID: "ship-" + env.IRID}

	// Dependency intelligence. Use the bundled, versioned local advisor; if it
	// cannot be loaded, record a warning and leave the check UNKNOWN.
	advisor, err := deps.NewLocalAdvisor()
	if err != nil {
		res.Warnings = append(res.Warnings, "dependency advisor unavailable: "+err.Error())
	} else {
		if dc, derr := deps.DepsCheck(env, advisor); derr == nil {
			res.Checks = append(res.Checks, dc)
		} else {
			res.Warnings = append(res.Warnings, "dependency analysis failed: "+derr.Error())
		}
	}

	// Run every registered rule. If no safe reader is available (e.g. no
	// sourceId), file-backed rules are skipped (UNKNOWN) rather than FAIL.
	for _, rule := range rules.All() {
		res.Checks = append(res.Checks, rule.Evaluate(ctx, env, reader))
	}

	res.Assessment = assessment.Evaluate(res.Checks, nil)
	return res
}

func (a *App) handleGetReport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, errors.New(errors.CodeNotFound, "shipcheck report not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res, nil)
}

func (a *App) handleGetFindings(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, errors.New(errors.CodeNotFound, "shipcheck report not found"))
		return
	}
	sevFilter := r.URL.Query().Get("severity")
	var findingsList []findings.Finding
	for _, c := range res.Checks {
		for _, f := range c.Findings {
			if sevFilter != "" && strings.ToLower(string(f.Severity)) != strings.ToLower(sevFilter) {
				continue
			}
			findingsList = append(findingsList, f)
		}
	}
	httpx.WriteJSON(w, http.StatusOK, findingsList, nil)
}

func (a *App) handleGetAssessment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, errors.New(errors.CodeNotFound, "shipcheck report not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res.Assessment, nil)
}

func (a *App) handleExport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, errors.New(errors.CodeNotFound, "shipcheck report not found"))
		return
	}
	kind := report.ExportKind(r.URL.Query().Get("format"))
	if kind == "" {
		kind = report.ExportJSON
	}
	body, err := report.Export(kind, res.Assessment, res.Checks)
	if err != nil {
		httpx.WriteError(w, errors.New(errors.CodeBadRequest, err.Error()))
		return
	}
	contentType := "application/json"
	if kind == report.ExportMarkdown {
		contentType = "text/markdown; charset=utf-8"
	} else if kind == report.ExportSARIF {
		contentType = "application/sarif+json"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "attachment; filename=shipcheck."+string(kind))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (a *App) handleSuppress(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, errors.New(errors.CodeNotFound, "shipcheck report not found"))
		return
	}
	var req struct {
		FindingID string `json:"findingId"`
		Suppressed bool `json:"suppressed"`
	}
	if err := httpx.DecodeJSON(w, r, &req, 64<<10); err != nil {
		httpx.WriteError(w, err)
		return
	}
	for ci := range res.Checks {
		for fi := range res.Checks[ci].Findings {
			if res.Checks[ci].Findings[fi].ID == req.FindingID {
				res.Checks[ci].Findings[fi].Suppressed = req.Suppressed
			}
		}
	}
	if err := a.store.Save(res); err != nil {
		httpx.WriteError(w, errors.New(errors.CodeInternal, "failed to persist suppression"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true}, nil)
}
