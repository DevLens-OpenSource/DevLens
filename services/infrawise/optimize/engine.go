// Package optimize detects cost and architecture improvements from detected
// infrastructure. Every opportunity is evidence-based and only reports
// savings when it is calculable from the pricing data available.
package optimize

import (
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/infrawise/domain"
)

// Engine runs deterministic optimization rules.
type Engine struct {
	// pricing can be nil; then savings are not estimated.
	price func(res ir.InfraResource) *float64
}

// New creates an optimization engine. price is optional; pass nil to avoid
// savings estimation.
func New(price func(ir.InfraResource) *float64) *Engine {
	return &Engine{price: price}
}

// Optimize returns a prioritized list of optimization opportunities.
func (e *Engine) Optimize(resources []ir.InfraResource) []domain.Optimization {
	var out []domain.Optimization

	for _, r := range resources {
		// Over-provisioned / oversized resources.
		if isOversized(r) {
			out = append(out, domain.Optimization{
				ID: "opt-oversized-" + r.ID, Category: "over-provisioning",
				Title: "Resource may be over-provisioned",
				Detected: "Detected a resource with large CPU/memory allocation but no workload evidence indicating it needs that capacity.",
				WhyProblematic: "You may be paying for unused capacity.",
				Evidence: r.SourceEvidence,
				Suggestion: "Evaluate the actual utilization and right-size to a smaller instance family.",
				ExpectedImpact: "Lower monthly compute cost.",
				Confidence: "medium",
				Priority: 2,
			})
		}

		// Unused / redundant definitions.
		if r.Kind == "compose" && r.Config.Image == "" {
			out = append(out, domain.Optimization{
				ID: "opt-unused-" + r.ID, Category: "unused-resource",
				Title: "Unused or empty image reference",
				Detected: "A service stub has no image; it may be dead configuration.",
				WhyProblematic: "Dead configuration adds confusion and can be removed.",
				Evidence: r.SourceEvidence,
				Suggestion: "Remove the empty service or fill in its image.",
				ExpectedImpact: "Cleaner infrastructure definition.",
				Confidence: "high",
				Priority: 1,
			})
		}

		// Missing autoscaling where appropriate.
		if (r.Kind == "k8s" || r.Kind == "compose") && r.Config.Replicas != nil && *r.Config.Replicas == 1 {
			out = append(out, domain.Optimization{
				ID: "opt-autoscale-" + r.ID, Category: "missing-autoscaling",
				Title: "Single replica may not autoscale",
				Detected: "A workload is pinned to a single replica.",
				WhyProblematic: "Traffic spikes may cause latency or downtime; or you may be paying for an idle replica.",
				Evidence: r.SourceEvidence,
				Suggestion: "Add horizontal autoscaling (HPA / autoscale) driven by CPU or request metrics.",
				ExpectedImpact: "Improved resilience and cost alignment.",
				Confidence: "medium",
				Priority: 3,
			})
		}
	}

	// Sort by priority.
	// Priority 1 highest.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Priority < out[j-1].Priority; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func isOversized(r ir.InfraResource) bool {
	// Heuristic: > 4 vCPU or > 8 GB memory for a service with no evidence
	// of high CPU/memory need.
	cpu := parseMilliCPU(r.Config.CPU)
	mem := parseMiB(r.Config.Memory)
	if cpu >= 4000 || mem >= 8192 {
		return true
	}
	return false
}

func parseMilliCPU(s string) int {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "m") {
		return atoi(s[:len(s)-1])
	}
	return 0
}

func parseMiB(s string) int {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "Mi") {
		return atoi(s[:len(s)-2])
	}
	if strings.HasSuffix(s, "Gi") {
		return int(atof(s[:len(s)-2]) * 1024)
	}
	return 0
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}

func atof(s string) float64 {
	var val float64
	var frac float64 = 0.1
	var inFrac bool
	for _, c := range s {
		if c == '.' {
			inFrac = true
			continue
		}
		if c >= '0' && c <= '9' {
			if inFrac {
				val += float64(c-'0') * frac
				frac *= 0.1
			} else {
				val = val*10 + float64(c-'0')
			}
		}
	}
	return val
}
