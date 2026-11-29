package main

import (
	"strings"
	"testing"

	"github.com/devlens/shared/ir"
)

func testEnv() *ir.Envelope {
	env := ir.NewEnvelope("ir-1", ir.Source{Type: "github", Location: "https://github.com/o/r"})
	env.GeneratedAt = "2026-11-29T00:00:00Z"
	env.Repository.Name = "r"
	env.Repository.FilesTotal = 10
	env.Repository.BytesTotal = 1000
	env.Repository.Languages = []ir.Language{{Name: "Go", Percentage: 80}}
	env.Repository.Frameworks = []ir.Framework{{Name: "none", Confidence: "high"}}
	env.Components = []ir.Component{
		{ID: "comp:a", Type: "service", Name: "orders", Language: "Go", Path: "svc/orders",
			SourceEvidence: []ir.Evidence{{File: "main.go", LineStart: 1, LineEnd: 10, Confidence: "high"}}},
	}
	env.Dependencies = []ir.Dependency{
		{ID: "dep:1", Kind: "service-call", From: "comp:a", To: "comp:b"},
	}
	env.APIEndpoints = []ir.APIEndpoint{
		{ID: "api:1", Method: "GET", Path: "/orders", HandlerFile: "main.go", ComponentID: "comp:a"},
	}
	env.Unsupported = []ir.Unsupported{
		{Kind: "file", Note: "unknown extension", Path: "x.xyz", Reason: "unsupported_grammar"},
	}
	return env
}

func TestGenerateJSON(t *testing.T) {
	env := testEnv()
	out, err := GenerateJSON(env)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\"schemaVersion\"", "\"repository\"", "\"components\"", "\"apiEndpoints\""} {
		if !strings.Contains(out, want) {
			t.Errorf("JSON report missing %s", want)
		}
	}
}

func TestGenerateMarkdown(t *testing.T) {
	env := testEnv()
	out, err := GenerateMarkdown(env)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# DevLens Architecture Report", "## Components", "## Dependencies", "## API Endpoints", "## Unsupported / Unknown", "orders", "GET /orders", "main.go:1-10"} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown report missing %q", want)
		}
	}
}

func TestMarkdownHandlesEmpty(t *testing.T) {
	env := ir.NewEnvelope("ir-2", ir.Source{Type: "github", Location: "https://github.com/o/r"})
	env.Repository.Name = "r"
	out, err := GenerateMarkdown(env)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "No components detected.") {
		t.Errorf("expected empty-state message, got: %s", out)
	}
}
