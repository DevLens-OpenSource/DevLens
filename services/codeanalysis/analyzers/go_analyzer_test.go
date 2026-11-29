package analyzers

import (
	"context"
	"testing"
)

func TestGoAnalyzerExtractsPackageAndImports(t *testing.T) {
	src := `package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("hi")
}
`
	a := &GoAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "main.go", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(res.Components))
	}
	if res.Components[0].Name != "main" {
		t.Errorf("expected package main, got %s", res.Components[0].Name)
	}
	if len(res.Dependencies) != 2 {
		t.Errorf("expected 2 imports, got %d", len(res.Dependencies))
	}
	if len(res.Dependencies[0].SourceEvidence) == 0 {
		t.Error("expected source evidence on dependency")
	}
}

func TestGoAnalyzerHandler(t *testing.T) {
	src := `package api

import "net/http"

func OrderHandler(w http.ResponseWriter, r *http.Request) {}
`
	a := &GoAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "api/routes.go", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.APIEndpoints) != 1 {
		t.Errorf("expected 1 endpoint, got %d", len(res.APIEndpoints))
	}
	if res.APIEndpoints[0].HandlerFile != "api/routes.go" {
		t.Errorf("unexpected handler file: %s", res.APIEndpoints[0].HandlerFile)
	}
}
