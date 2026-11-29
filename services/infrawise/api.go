package main

import (
	"net/http"

	"github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/ir"
	"github.com/devlens/shared/logging"

	"github.com/devlens/infrawise/domain"
	"github.com/devlens/infrawise/optimize"
	"github.com/devlens/infrawise/pricing"
	"github.com/devlens/infrawise/recommend"
)

// App wires the InfraWise service.
type App struct {
	store ReportStore
	log   *logging.Logger
}

// analyzeRequest asks for an InfraWise analysis of an IR envelope.
type analyzeRequest struct {
	IR         ir.Envelope              `json:"ir"`
	JobID      string                   `json:"jobId,omitempty"`
	Assumptions domain.WorkloadAssumptions `json:"assumptions,omitempty"`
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

	report := a.analyze(&req.IR, req.JobID, req.Assumptions)
	if err := a.store.Save(report); err != nil {
		// Save failure is non-fatal to the analysis result; surface a warning.
		a.log.Error("failed to persist infra report", "err", err.Error())
		report.Warnings = append(report.Warnings, "report could not be persisted")
	}

	httpx.WriteJSON(w, http.StatusOK, report, nil)
}

// analyze runs the full InfraWise pipeline over an IR envelope. It never
// throws if infra features are absent: it returns an honest, mostly-empty
// report. It is fully deterministic.
func (a *App) analyze(env *ir.Envelope, jobID string, assumptions domain.WorkloadAssumptions) *domain.InfraWiseReport {
	report := domain.NewReport("infra-"+env.IRID, env.IRID)
	report.JobID = jobID

	// 1. Resources: consume IR InfraResources (already detected by codeanalysis).
	report.Resources = env.InfraResources
	if len(env.InfraResources) == 0 && len(env.Infra) == 0 {
		report.Warnings = append(report.Warnings, "no infrastructure resources detected")
	}

	// Report unsupported/undetected configs honestly.
	for _, u := range env.Unsupported {
		if u.Kind == "infrastructure" {
			report.Unsupported = append(report.Unsupported, u)
		}
	}

	// 2. Assumptions (user-provided; marked as assumptions).
	report.Assumptions = assumptions
	if !assumptions.Set {
		report.Warnings = append(report.Warnings, "no workload assumptions provided; cost and sizing estimates are limited")
	}

	// 3. Recommendations (deterministic).
	engine := recommend.New()
	report.Recommendations = engine.Recommend(env.InfraResources, env.Dependencies, assumptions)

	// 4. Cost estimates (provider-agnostic; sample datasets).
	pricingEngine := pricing.NewEngine()
	if est, warnings := pricingEngine.Estimate(env.InfraResources, assumptions); est != nil {
		report.CostEstimates = append(report.CostEstimates, *est)
		report.Warnings = append(report.Warnings, warnings...)
	} else {
		report.Warnings = append(report.Warnings, "no cost estimate could be produced (no priced resources)")
	}

	// 5. Optimizations (deterministic).
	optEngine := optimize.New(func(res ir.InfraResource) *float64 { return nil })
	report.Optimizations = optEngine.Optimize(env.InfraResources)

	return report
}

func (a *App) handleGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	report, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, errors.New(errors.CodeNotFound, "infra report not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, report, nil)
}

