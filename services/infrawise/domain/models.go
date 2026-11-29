// Package domain defines the InfraWise result model. It is versioned and
// separate from the shared IR: it enriches detected infrastructure with
// assumptions, recommendations, cost estimates, and optimizations.
package domain

import (
	"time"

	"github.com/devlens/shared/ir"
)

// Version is the InfraWise report model version.
const Version = "1.0.0"

// InfraWiseReport is the top-level result of an InfraWise analysis.
type InfraWiseReport struct {
	ReportID   string    `json:"reportId"`
	Version    string    `json:"version"`
	JobID      string    `json:"jobId,omitempty"`
	IRID       string    `json:"irId"`
	GeneratedAt time.Time `json:"generatedAt"`

	// Detected infrastructure from the IR.
	Resources []ir.InfraResource `json:"resources"`

	// User-provided workload assumptions (optional).
	Assumptions WorkloadAssumptions `json:"assumptions"`

	// Deterministic architecture recommendations.
	Recommendations []Recommendation `json:"recommendations,omitempty"`

	// Cloud cost estimates.
	CostEstimates []CostEstimate `json:"costEstimates,omitempty"`

	// Optimization opportunities.
	Optimizations []Optimization `json:"optimizations,omitempty"`

	// Unsupported/undetected configs reported honestly.
	Unsupported []ir.Unsupported `json:"unsupported,omitempty"`

	// Warnings about data limitations (missing inputs, outdated pricing).
	Warnings []string `json:"warnings,omitempty"`
}

// WorkloadAssumptions captures user-provided assumptions for analysis. These
// are clearly marked as assumptions, not detected facts.
type WorkloadAssumptions struct {
	// ExpectedTraffic is an approximate workload descriptor, e.g. "low",
	// "medium", "high". Used only when the user provides it.
	ExpectedTraffic string `json:"expectedTraffic,omitempty"`
	ConcurrentUsers int    `json:"concurrentUsers,omitempty"`
	Region          string `json:"region,omitempty"`
	Availability    string `json:"availability,omitempty"` // single|multi-zone|multi-region
	Currency        string `json:"currency,omitempty"`

	// Set indicates whether any assumptions were provided. If false, cost
	// and sizing estimates are limited.
	Set bool `json:"set"`
}

// Recommendation is a deterministic architecture alternative.
type Recommendation struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Archetype  string           `json:"archetype"` // vm|container|managed-k8s|serverless|managed-service|hybrid
	Suitability int              `json:"suitability"` // 0..100 heuristic ranking
	Advantages  []string         `json:"advantages,omitempty"`
	Disadvantages []string       `json:"disadvantages,omitempty"`
	EstimatedCost *CostEstimate  `json:"estimatedCost,omitempty"`
	TradeOffs   []string         `json:"tradeOffs,omitempty"`
	DependsOn   []string         `json:"dependsOn,omitempty"`
	Confidence  string           `json:"confidence"`
	Evidence    []ir.Evidence   `json:"evidence,omitempty"`
}

// CostEstimate is a provider-agnostic monthly cost estimate.
type CostEstimate struct {
	Provider   string          `json:"provider"`
	Region     string          `json:"region,omitempty"`
	Currency   string          `json:"currency"`
	MonthlyTotal float64        `json:"monthlyTotal"`
	Items      []CostItem      `json:"items"`
	Source     string          `json:"source"`
	LastUpdated string         `json:"lastUpdated"`
	Disclaimer string           `json:"disclaimer"`
	Uncertainty string         `json:"uncertainty"` // low|medium|high
}

// CostItem is a single priced line item.
type CostItem struct {
	ResourceID   string  `json:"resourceId"`
	Description  string  `json:"description"`
	Quantity     float64 `json:"quantity"`
	Unit         string  `json:"unit"`
	UnitPrice    float64 `json:"unitPrice"`
	MonthlyCost  float64 `json:"monthlyCost"`
	IsUsageBased bool    `json:"isUsageBased"`
}

// Optimization is a detected cost/architecture improvement.
type Optimization struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Category    string   `json:"category"` // over-provisioning|unused-resource|expensive-managed|missing-autoscaling|inefficient-architecture
	Detected    string   `json:"detected"`
	WhyProblematic string `json:"whyProblematic"`
	Evidence    []ir.Evidence `json:"evidence,omitempty"`
	Suggestion  string   `json:"suggestion"`
	ExpectedImpact string `json:"expectedImpact"`
	PotentialSavings *float64 `json:"potentialSavings,omitempty"`
	TradeOffs   []string `json:"tradeOffs,omitempty"`
	Confidence  string   `json:"confidence"`
	Priority    int      `json:"priority"` // 1 (highest) .. n
}

// NewReport creates an empty versioned report.
func NewReport(reportID, irID string) *InfraWiseReport {
	return &InfraWiseReport{
		ReportID: reportID,
		Version:  Version,
		IRID:     irID,
		GeneratedAt: time.Now().UTC(),
		Assumptions: WorkloadAssumptions{Currency: "USD"},
	}
}
