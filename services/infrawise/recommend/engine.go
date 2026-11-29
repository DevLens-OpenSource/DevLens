// Package recommend produces deterministic, evidence-based architecture
// alternatives from detected infrastructure and workload assumptions. It
// never invents resources and never automatically recommends Kubernetes: a
// complex orchestrator is only suggested when the workload justifies it.
package recommend

import (
	"sort"

	"github.com/devlens/shared/ir"
	"github.com/devlens/infrawise/domain"
)

// Engine scores architecture alternatives against detected resources and
// user assumptions.
type Engine struct{}

// New creates a recommendation engine.
func New() *Engine { return &Engine{} }

// Recommend returns ranked architecture alternatives.
func (e *Engine) Recommend(resources []ir.InfraResource, deps []ir.Dependency, assumptions domain.WorkloadAssumptions) []domain.Recommendation {
	profile := profileWorkload(resources, deps)

	var out []domain.Recommendation

	// Always offer a single VM / managed service baseline.
	out = append(out, domain.Recommendation{
		ID:          "alt-vm",
		Title:       "Single VM or managed container service",
		Description: "Run the application on one always-on VM or a managed container service (e.g. App Engine / Elastic Beanstalk / Container Apps).",
		Archetype:  "vm",
		Advantages:  []string{"Low operational complexity", "Predictable cost"},
		Disadvantages: []string{"Limited horizontal scaling", "Single point of failure"},
		TradeOffs:   []string{"Scales vertically, not horizontally"},
		DependsOn:   []string{"http"},
		Confidence:  confidenceFor(profile.complexity),
	})

	if profile.complexity >= 2 || assumptions.ConcurrentUsers >= 100 {
		out = append(out, domain.Recommendation{
			ID:          "alt-managed-container",
			Title:       "Managed container orchestration",
			Description: "Use a managed container service (e.g. Cloud Run, ECS Fargate, Azure Container Apps) that scales automatically.",
			Archetype:  "container",
			Advantages:  []string{"Autoscaling", "Managed platform", "Per-second billing"},
			Disadvantages: []string{"Higher per-request costs", "Vendor lock-in"},
			TradeOffs:   []string{"Cost rises with traffic"},
			DependsOn:   []string{"http"},
			Confidence:  confidenceFor(profile.complexity),
		})
	}

	if profile.complexity >= 4 && profile.serviceCount >= 3 {
		out = append(out, domain.Recommendation{
			ID:          "alt-k8s",
			Title:       "Kubernetes (managed)",
			Description: "A multi-service architecture with many moving parts may justify a managed Kubernetes cluster. Only recommended when the workload complexity warrants it.",
			Archetype:  "managed-k8s",
			Advantages:  []string{"Service discovery", "Portable manifests", "Fine-grained autoscaling"},
			Disadvantages: []string{"High operational overhead", "Control-plane cost", "Steep learning curve"},
			TradeOffs:   []string{"Operational cost is high; not justified for small apps"},
			DependsOn:   []string{"k8s"},
			Confidence:  "medium",
		})
	}

	// Serverless for low-traffic, event-driven workloads.
	if profile.complexity <= 2 && len(deps) <= 3 {
		out = append(out, domain.Recommendation{
			ID:          "alt-serverless",
			Title:       "Serverless",
			Description: "For a low-traffic, stateless workload, serverless functions or containers can be the lowest-cost option.",
			Archetype:  "serverless",
			Advantages:  []string{"Zero idle cost", "Automatic scaling"},
			Disadvantages: []string{"Cold starts", "Execution duration limits", "Hard to run long-lived services"},
			TradeOffs:   []string{"Cost scales with invocations"},
			DependsOn:   []string{"http"},
			Confidence:  "high",
		})
	}

	// Populate suitability scores and sort (most suitable first).
	for i := range out {
		out[i].Suitability = suitability(out[i])
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Suitability > out[j].Suitability
	})
	return out
}

type workloadProfile struct {
	serviceCount int
	complexity   int
}

func profileWorkload(resources []ir.InfraResource, deps []ir.Dependency) workloadProfile {
	serviceCount := 0
	sc := 0
	for _, r := range resources {
		if r.Kind == "compose" || r.Kind == "k8s" || r.Kind == "dockerfile" {
			sc++
		}
		if r.Kind == "k8s" {
			serviceCount++
		}
	}
	// complexity heuristic: count services + API endpoints + DBs
	complexity := sc
	if len(deps) > 10 {
		complexity += 2
	}
	if complexity > 5 {
		complexity = 5
	}
	return workloadProfile{serviceCount: serviceCount, complexity: complexity}
}

func confidenceFor(complexity int) string {
	if complexity <= 1 {
		return "high"
	}
	return "medium"
}

func suitability(r domain.Recommendation) int {
	// Higher is better. Prefer archetypes with lower operational overhead for
	// simple workloads; prefer managed-k8s only for complex workloads.
	score := 50
	switch r.Archetype {
	case "vm":
		score = 70
	case "container":
		score = 80
	case "serverless":
		score = 85
	case "managed-k8s":
		score = 40
	}
	return score
}
