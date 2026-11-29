package main

import (
	"testing"
)

func TestMemoryJobStoreCRUD(t *testing.T) {
	s := NewMemoryJobStore()
	job := NewJob("job-1", SourceRef{Type: "github", URL: "https://github.com/owner/repo"})

	if err := s.Create(job); err != nil {
		t.Fatal(err)
	}
	got, ok := s.Get("job-1")
	if !ok {
		t.Fatal("job not found")
	}
	if got.ID != "job-1" {
		t.Errorf("unexpected id: %s", got.ID)
	}
	if got.Status != StatusPending {
		t.Errorf("expected pending, got %s", got.Status)
	}

	got.SetStatus(StatusCompleted)
	if err := s.Update(got); err != nil {
		t.Fatal(err)
	}
	got2, _ := s.Get("job-1")
	if got2.Status != StatusCompleted {
		t.Errorf("expected completed, got %s", got2.Status)
	}

	if len(s.List()) != 1 {
		t.Errorf("expected 1 job, got %d", len(s.List()))
	}
}

func TestJobProgressClamped(t *testing.T) {
	job := NewJob("job-2", SourceRef{Type: "github", URL: "https://github.com/owner/repo"})
	job.SetProgress(1.5)
	if job.Progress != 1.0 {
		t.Errorf("progress not clamped high: %f", job.Progress)
	}
	job.SetProgress(-0.5)
	if job.Progress != 0.0 {
		t.Errorf("progress not clamped low: %f", job.Progress)
	}
}

func TestJobStepsAndErrors(t *testing.T) {
	job := NewJob("job-3", SourceRef{Type: "github", URL: "https://github.com/owner/repo"})
	job.AddStep(JobStep{Name: "acquire", Status: "running"})
	job.AddError("ACQUIRE_FAILED", "failed")

	if len(job.Steps) != 1 {
		t.Errorf("expected 1 step, got %d", len(job.Steps))
	}
	if len(job.Errors) != 1 {
		t.Errorf("expected 1 error, got %d", len(job.Errors))
	}
	if job.Errors[0].Code != "ACQUIRE_FAILED" {
		t.Errorf("unexpected error code: %s", job.Errors[0].Code)
	}
}

func TestJobModeDefaultIsFull(t *testing.T) {
	job := NewJob("job-mode-1", SourceRef{Type: "github", URL: "https://github.com/owner/repo"})
	if job.Mode != ModeFull {
		t.Errorf("expected default mode full, got %s", job.Mode)
	}
	job2 := NewJobMode("job-mode-2", SourceRef{Type: "github", URL: "https://github.com/owner/repo"}, ModeShipCheck)
	if job2.Mode != ModeShipCheck {
		t.Errorf("expected shipcheck mode, got %s", job2.Mode)
	}
}

func TestJobSetModuleIdempotent(t *testing.T) {
	job := NewJob("job-mod-1", SourceRef{Type: "github", URL: "https://github.com/owner/repo"})
	job.SetModule(ModuleResult{Module: "infrawise", Status: ModuleCompleted, ArtifactID: "infra-1"})
	if len(job.Modules) != 1 {
		t.Fatalf("expected 1 module, got %d", len(job.Modules))
	}
	job.SetModule(ModuleResult{Module: "infrawise", Status: ModuleFailed, Error: "boom"})
	if len(job.Modules) != 1 {
		t.Fatalf("expected still 1 module, got %d", len(job.Modules))
	}
	if job.Modules[0].Status != ModuleFailed {
		t.Errorf("expected module failed after update, got %s", job.Modules[0].Status)
	}
}
