package pricing

import (
	"testing"

	"github.com/devlens/shared/ir"
	"github.com/devlens/infrawise/domain"
)

func TestEstimateAWSInstance(t *testing.T) {
	e := NewEngine()
	resources := []ir.InfraResource{
		{ID: "r1", Kind: "terraform", Subtype: "aws_instance", Provider: "aws",
			Config: ir.InfraConfig{CPU: "2", Memory: "8Gi"}},
	}
	est, warnings := e.Estimate(resources, domain.WorkloadAssumptions{Region: "us-east-1", Currency: "USD", Set: true})
	if est == nil {
		t.Fatalf("expected estimate, got nil; warnings=%v", warnings)
	}
	if est.Provider != "aws" {
		t.Errorf("provider = %s, want aws", est.Provider)
	}
	if len(est.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(est.Items))
	}
	if est.MonthlyTotal <= 0 {
		t.Errorf("expected positive total, got %f", est.MonthlyTotal)
	}
	if est.Source == "" || est.LastUpdated == "" || est.Disclaimer == "" {
		t.Error("estimate must carry provenance (source, lastUpdated, disclaimer)")
	}
}

func TestEstimateIgnoresUnpriced(t *testing.T) {
	e := NewEngine()
	resources := []ir.InfraResource{
		{ID: "r1", Kind: "compose", Subtype: "service", Provider: "none"},
	}
	est, _ := e.Estimate(resources, domain.WorkloadAssumptions{Region: "us-east-1", Currency: "USD"})
	if est != nil {
		t.Errorf("expected no estimate for self-hosted, got %+v", est)
	}
}

func TestUnsupportedProviderWarns(t *testing.T) {
	e := NewEngine()
	resources := []ir.InfraResource{
		{ID: "r1", Kind: "terraform", Subtype: "custom_thing", Provider: "mysterycloud"},
	}
	_, warnings := e.Estimate(resources, domain.WorkloadAssumptions{Region: "us-east-1", Currency: "USD"})
	if len(warnings) == 0 {
		t.Error("expected a warning for unknown provider")
	}
}
