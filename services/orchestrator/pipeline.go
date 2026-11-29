package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/ir"
	"github.com/devlens/shared/logging"
)

// Pipeline coordinates the analysis flow across services.
type Pipeline struct {
	repoBase  string
	codeBase  string
	graphBase string
	reportBase string
	infraBase string
	shipBase string
	client    *http.Client
	log       *logging.Logger
}

func NewPipeline(repoBase, codeBase, graphBase, reportBase, infraBase, shipBase string, log *logging.Logger) *Pipeline {
	return &Pipeline{
		repoBase:  repoBase,
		codeBase:  codeBase,
		graphBase: graphBase,
		reportBase: reportBase,
		infraBase: infraBase,
		shipBase: shipBase,
		client:    httpx.NewClient(5 * time.Minute),
		log:       log,
	}
}

// postJSON performs a POST with a JSON body and returns the status code.
func (p *Pipeline) postJSON(ctx context.Context, url string, body any) (int, []byte, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, out, nil
}

// acquire fetches and scans a source via the repository service.
func (p *Pipeline) acquire(ctx context.Context, src SourceRef) (string, error) {
	bodyMap := map[string]string{"url": src.URL}
	if src.LocalPath != "" {
		bodyMap["localPath"] = src.LocalPath
	}
	status, body, err := p.postJSON(ctx, p.repoBase+"/api/v1/acquire", bodyMap)
	if err != nil {
		return "", serr.Wrap(serr.CodeAcquireFailed, "repository service unreachable", err)
	}
	if status >= 300 {
		return "", serr.New(serr.CodeAcquireFailed, "repository service returned "+fmt.Sprint(status))
	}

	var env struct {
		Data struct {
			SourceID string `json:"sourceId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "", serr.Wrap(serr.CodeAcquireFailed, "bad repository response", err)
	}
	sourceID := env.Data.SourceID
	if sourceID == "" {
		return "", serr.New(serr.CodeAcquireFailed, "repository returned empty sourceId")
	}
	return sourceID, nil
}

// discover asks code analysis to discover languages and build an IR envelope.
func (p *Pipeline) discover(ctx context.Context, sourceID, sourceURL string) (*ir.Envelope, error) {
	status, body, err := p.postJSON(ctx, p.codeBase+"/api/v1/analysis/discover", map[string]string{
		"sourceId": sourceID,
		"url":      sourceURL,
	})
	if err != nil {
		return nil, serr.Wrap(serr.CodeInternal, "code analysis service unreachable", err)
	}
	if status >= 300 {
		return nil, serr.New(serr.CodeInternal, "code analysis returned "+fmt.Sprint(status))
	}

	var env struct {
		Data struct {
			IR *ir.Envelope `json:"ir"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, serr.Wrap(serr.CodeInternal, "bad code analysis response", err)
	}
	if env.Data.IR == nil {
		return nil, serr.New(serr.CodeInternal, "code analysis returned no IR")
	}
	return env.Data.IR, nil
}

// buildGraph sends IR to the graph service.
func (p *Pipeline) buildGraph(ctx context.Context, irEnv *ir.Envelope) (string, error) {
	status, body, err := p.postJSON(ctx, p.graphBase+"/api/v1/graphs", *irEnv)
	if err != nil {
		return "", serr.Wrap(serr.CodeInternal, "graph service unreachable", err)
	}
	if status >= 300 {
		return "", serr.New(serr.CodeInternal, "graph service returned "+fmt.Sprint(status))
	}

	var env struct {
		Data struct {
			GraphID string `json:"graphId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "", serr.Wrap(serr.CodeInternal, "bad graph response", err)
	}
	return env.Data.GraphID, nil
}

// generateReport sends IR + format to the report service.
func (p *Pipeline) generateReport(ctx context.Context, irEnv *ir.Envelope) (string, error) {
	status, body, err := p.postJSON(ctx, p.reportBase+"/api/v1/reports", map[string]any{
		"format": "markdown",
		"ir":    irEnv,
	})
	if err != nil {
		return "", serr.Wrap(serr.CodeInternal, "report service unreachable", err)
	}
	if status >= 300 {
		return "", serr.New(serr.CodeInternal, "report service returned "+fmt.Sprint(status))
	}

	var env struct {
		Data struct {
			ReportID string `json:"reportId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "", serr.Wrap(serr.CodeInternal, "bad report response", err)
	}
	return env.Data.ReportID, nil
}

// analyzeInfra asks the InfraWise service to analyze an IR envelope. It is
// non-fatal: failures are returned as errors but do not fail the job.
func (p *Pipeline) analyzeInfra(ctx context.Context, irEnv *ir.Envelope, jobID string) (string, error) {
	if p.infraBase == "" {
		return "", serr.New(serr.CodeInternal, "infrawise service not configured")
	}
	status, body, err := p.postJSON(ctx, p.infraBase+"/api/v1/infrawise/analyze", map[string]any{
		"ir":    irEnv,
		"jobId": jobID,
	})
	if err != nil {
		return "", serr.Wrap(serr.CodeInternal, "infrawise service unreachable", err)
	}
	if status >= 300 {
		return "", serr.New(serr.CodeInternal, "infrawise returned "+fmt.Sprint(status))
	}
	var env struct {
		Data struct {
			ReportID string `json:"reportId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "", serr.Wrap(serr.CodeInternal, "bad infrawise response", err)
	}
	if env.Data.ReportID == "" {
		return "", serr.New(serr.CodeInternal, "infrawise returned no reportId")
	}
	return env.Data.ReportID, nil
}

// analyzeShipCheck asks the ShipCheck service to assess production readiness.
// It is non-fatal: failures do not fail the job; RepoMap and InfraWise
// results remain intact.
func (p *Pipeline) analyzeShipCheck(ctx context.Context, irEnv *ir.Envelope, jobID, sourceID string) (string, error) {
	if p.shipBase == "" {
		return "", serr.New(serr.CodeInternal, "shipcheck service not configured")
	}
	status, body, err := p.postJSON(ctx, p.shipBase+"/api/v1/shipcheck/analyze", map[string]any{
		"ir":       irEnv,
		"jobId":    jobID,
		"sourceId": sourceID,
	})
	if err != nil {
		return "", serr.Wrap(serr.CodeInternal, "shipcheck service unreachable", err)
	}
	if status >= 300 {
		return "", serr.New(serr.CodeInternal, "shipcheck returned "+fmt.Sprint(status))
	}
	var env struct {
		Data struct {
			ReportID string `json:"reportId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "", serr.Wrap(serr.CodeInternal, "bad shipcheck response", err)
	}
	if env.Data.ReportID == "" {
		return "", serr.New(serr.CodeInternal, "shipcheck returned no reportId")
	}
	return env.Data.ReportID, nil
}

// run executes the pipeline steps for a job.
func (p *Pipeline) run(ctx context.Context, job *Job) {
	job.SetStatus(StatusAcquiring)
	job.SetProgress(0.05)
	job.AddStep(JobStep{Name: "acquire", Status: "running"})

	sourceID, err := p.acquire(ctx, job.Source)
	if err != nil {
		job.SetStep("acquire", "failed", err.Error())
		job.SetStatus(StatusFailed)
		job.AddError(string(serr.CodeAcquireFailed), "Failed to acquire repository")
		return
	}
	job.SetStep("acquire", "done", "source="+sourceID)
	job.Result = &JobResult{SourceID: sourceID}

	job.SetStatus(StatusAnalysing)
	job.SetProgress(0.4)
	job.SetStep("analyse", "running", "")
	irEnv, err := p.discover(ctx, sourceID, job.Source.URL)
	if err != nil {
		job.SetStep("analyse", "failed", err.Error())
		job.SetStatus(StatusFailed)
		job.AddError(string(serr.CodeInternal), "Failed to analyse repository")
		return
	}
	job.SetStep("analyse", "done", "discovery complete")

	job.SetProgress(0.7)
	job.SetStep("graph", "running", "")
	graphID, err := p.buildGraph(ctx, irEnv)
	if err != nil {
		job.SetStep("graph", "failed", err.Error())
		job.SetStatus(StatusFailed)
		job.AddError(string(serr.CodeInternal), "Failed to build graph")
		return
	}
	job.SetStep("graph", "done", "graph="+graphID)

	job.SetProgress(0.85)
	job.SetStep("report", "running", "")
	reportID, err := p.generateReport(ctx, irEnv)
	if err != nil {
		job.SetStep("report", "failed", err.Error())
		job.SetStatus(StatusFailed)
		job.AddError(string(serr.CodeInternal), "Failed to generate report")
		return
	}
	job.SetStep("report", "done", "report="+reportID)

	// InfraWise is optional and non-fatal: even if the infra analysis fails
	// or the service is unavailable, RepoMap results remain intact.
	job.SetProgress(0.95)
	job.SetStep("infrawise", "running", "")
	infraID, infraErr := p.analyzeInfra(ctx, irEnv, job.ID)
	if infraErr != nil {
		job.SetStep("infrawise", "failed", infraErr.Error())
	} else {
		job.SetStep("infrawise", "done", "infra="+infraID)
	}

	// ShipCheck is optional and non-fatal: failures must never break RepoMap
	// or InfraWise results.
	job.SetStep("shipcheck", "running", "")
	shipID, shipErr := p.analyzeShipCheck(ctx, irEnv, job.ID, sourceID)
	if shipErr != nil {
		job.SetStep("shipcheck", "failed", shipErr.Error())
	} else {
		job.SetStep("shipcheck", "done", "ship="+shipID)
	}

	if job.Result == nil {
		job.Result = &JobResult{}
	}
	job.Result.GraphID = graphID
	job.Result.ReportID = reportID
	if infraErr == nil {
		job.Result.InfraReportID = infraID
	}
	if shipErr == nil {
		job.Result.ShipCheckReportID = shipID
	}

	job.SetStatus(StatusCompleted)
	job.SetProgress(1.0)
}
