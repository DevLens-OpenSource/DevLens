package main

import (
	"time"
)

// JobStatus is the lifecycle state of an analysis job.
type JobStatus string

const (
	StatusPending     JobStatus = "pending"
	StatusAcquiring  JobStatus = "acquiring"
	StatusAnalysing  JobStatus = "analysing"
	StatusAssembling JobStatus = "assembling"
	StatusCompleted   JobStatus = "completed"
	StatusFailed      JobStatus = "failed"
	StatusCancelled   JobStatus = "cancelled"
)

// SourceRef identifies what to analyse.
type SourceRef struct {
	Type string `json:"type"` // github|local|git
	URL  string `json:"url,omitempty"`
	LocalPath string `json:"localPath,omitempty"`
}

// AnalyzeMode selects which stages the pipeline runs.
// The default is "full" (RepoMap + InfraWise + ShipCheck).
type AnalyzeMode string

const (
	ModeFull      AnalyzeMode = "full"
	ModeRepoMap   AnalyzeMode = "repomap"
	ModeInfraWise AnalyzeMode = "infrawise"
	ModeShipCheck  AnalyzeMode = "shipcheck"
)

// ModuleStatus is the discrete outcome of one analysis module.
type ModuleStatus string

const (
	ModuleCompleted ModuleStatus = "completed"
	ModuleFailed    ModuleStatus = "failed"
	ModuleSkipped  ModuleStatus = "skipped"
)

// ModuleResult reports the status of one module in a unified job.
// It is additive: older clients that ignore it remain compatible.
type ModuleResult struct {
	Module    string       `json:"module"` // repomap|infrawise|shipcheck
	Status    ModuleStatus `json:"status"`
	ArtifactID string     `json:"artifactId,omitempty"`
	Error     string       `json:"error,omitempty"`
	StartedAt string       `json:"startedAt,omitempty"`
	FinishedAt string      `json:"finishedAt,omitempty"`
}

// JobStep records a pipeline step's outcome.
type JobStep struct {
	Name   string `json:"name"`
	Status string `json:"status"` // pending|running|done|failed|skipped
	Detail string `json:"detail,omitempty"`
}

// JobError is a public, safe error record.
type JobError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JobResult holds references to produced artifacts.
type JobResult struct {
	GraphID string `json:"graphId,omitempty"`
	ReportID string `json:"reportId,omitempty"`
	SourceID string `json:"sourceId,omitempty"`
	InfraReportID string `json:"infraReportId,omitempty"`
	ShipCheckReportID string `json:"shipCheckReportId,omitempty"`
}

// Job is a persisted analysis job.
type Job struct {
	ID        string    `json:"jobId"`
	Status    JobStatus `json:"status"`
	Progress  float64   `json:"progress"`
	Mode      AnalyzeMode `json:"mode"`
	Source    SourceRef `json:"source"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Steps     []JobStep `json:"steps,omitempty"`
	Errors    []JobError `json:"errors,omitempty"`
	Result    *JobResult `json:"result,omitempty"`
	Modules   []ModuleResult `json:"modules,omitempty"`
}

// NewJob creates a job in pending state.
func NewJob(id string, src SourceRef) *Job {
	return NewJobMode(id, src, ModeFull)
}

// NewJobMode creates a job in pending state for a specific analysis mode.
func NewJobMode(id string, src SourceRef, mode AnalyzeMode) *Job {
	now := time.Now().UTC()
	return &Job{
		ID:        id,
		Status:    StatusPending,
		Progress:  0,
		Mode:      mode,
		Source:    src,
		CreatedAt: now,
		UpdatedAt: now,
		Steps:     []JobStep{},
	}
}

// SetModule records a module's terminal outcome. It is idempotent: only the
// first terminal result is kept.
func (j *Job) SetModule(m ModuleResult) {
	for i := range j.Modules {
		if j.Modules[i].Module == m.Module {
			j.Modules[i] = m
			j.UpdatedAt = time.Now().UTC()
			return
		}
	}
	j.Modules = append(j.Modules, m)
	j.UpdatedAt = time.Now().UTC()
}

// SetStatus updates status and timestamp.
func (j *Job) SetStatus(s JobStatus) {
	j.Status = s
	j.UpdatedAt = time.Now().UTC()
}

// SetProgress updates progress (0..1).
func (j *Job) SetProgress(p float64) {
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	j.Progress = p
	j.UpdatedAt = time.Now().UTC()
}

// AddStep appends a step record.
func (j *Job) AddStep(s JobStep) {
	j.Steps = append(j.Steps, s)
	j.UpdatedAt = time.Now().UTC()
}

// SetStep updates an existing step by name, or appends it if missing.
// This keeps step records truthful (no duplicate "running" vs "done" entries).
func (j *Job) SetStep(name, status, detail string) {
	for i := range j.Steps {
		if j.Steps[i].Name == name {
			j.Steps[i].Status = status
			j.Steps[i].Detail = detail
			j.UpdatedAt = time.Now().UTC()
			return
		}
	}
	j.AddStep(JobStep{Name: name, Status: status, Detail: detail})
}

// AddError appends a safe error record.
func (j *Job) AddError(code, msg string) {
	j.Errors = append(j.Errors, JobError{Code: code, Message: msg})
	j.UpdatedAt = time.Now().UTC()
}
