package recommend

import (
	"fmt"
	"testing"

	"github.com/devlens/shared/ir"
	"github.com/devlens/infrawise/domain"
)

func TestRecommendSimpleWorkloadOffersVMNotK8s(t *testing.T) {
	e := New()
	// One service, no deps: should suggest VM + serverless, NOT k8s.
	res := []ir.InfraResource{
		{ID: "c1", Kind: "compose", Subtype: "service", Provider: "none"},
	}
	recs := e.Recommend(res, nil, domain.WorkloadAssumptions{})
	if len(recs) == 0 {
		t.Fatal("expected recommendations")
	}
	for _, r := range recs {
		if r.Archetype == "managed-k8s" {
			t.Errorf("should not recommend k8s for a simple workload: %+v", r)
		}
	}
}

func TestRecommendComplexWorkloadCanOfferK8s(t *testing.T) {
	e := New()
	// Many services/deps: k8s may be justified.
	res := []ir.InfraResource{}
	for i := 0; i < 6; i++ {
		res = append(res, ir.InfraResource{ID: fmt.Sprintf("s%d", i), Kind: "k8s", Subtype: "Deployment", Provider: "none"})
	}
	deps := []ir.Dependency{}
	for i := 0; i < 15; i++ {
		deps = append(deps, ir.Dependency{ID: "d", From: "a", To: "b", Kind: "import"})
	}
	recs := e.Recommend(res, deps, domain.WorkloadAssumptions{ConcurrentUsers: 200})
	foundK8s := false
	for _, r := range recs {
		if r.Archetype == "managed-k8s" {
			foundK8s = true
		}
	}
	if !foundK8s {
		t.Error("expected a k8s alternative for a complex workload")
	}
}

func TestRecommendationsDeterministic(t *testing.T) {
	e := New()
	res := []ir.InfraResource{{ID: "c1", Kind: "compose", Subtype: "service", Provider: "none"}}
	a := e.Recommend(res, nil, domain.WorkloadAssumptions{})
	b := e.Recommend(res, nil, domain.WorkloadAssumptions{})
	if len(a) != len(b) {
		t.Fatalf("deterministic length mismatch: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i].Archetype != b[i].Archetype {
			t.Errorf("deterministic order mismatch at %d: %s vs %s", i, a[i].Archetype, b[i].Archetype)
		}
	}
}
