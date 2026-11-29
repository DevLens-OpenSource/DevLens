// Package findings defines the ShipCheck finding model and severity/confidence
// semantics. It is shared by the rules engine, assessment, and report formats.
package findings

// Severity ranks the impact of a finding.
type Severity string

const (
	SeverityCritical     Severity = "critical"
	SeverityHigh         Severity = "high"
	SeverityMedium       Severity = "medium"
	SeverityLow          Severity = "low"
	SeverityInformational Severity = "informational"
)

// Rank returns a numeric ordering for sorting (higher = more severe).
func (s Severity) Rank() int {
	switch s {
	case SeverityCritical:
		return 5
	case SeverityHigh:
		return 4
	case SeverityMedium:
		return 3
	case SeverityLow:
		return 2
	default:
		return 1
	}
}

// Confidence expresses how certain we are a finding is real.
type Confidence string

const (
	ConfidenceConfirmed Confidence = "confirmed"
	ConfidencePotential Confidence = "potential"
	ConfidenceUncertain Confidence = "uncertain"
)

// Category is the ShipCheck assessment category.
type Category string

const (
	CategorySecurity    Category = "security"
	CategoryReliability Category = "reliability"
	CategoryTesting     Category = "testing"
	CategoryDeployment  Category = "deployment"
	CategoryOperations  Category = "operations"
)

// Status is the outcome of a single check.
type Status string

const (
	StatusPass          Status = "PASS"
	StatusFail          Status = "FAIL"
	StatusUnknown       Status = "UNKNOWN"
	StatusNotApplicable Status = "NOT_APPLICABLE"
)

// Evidence is a pointer to source lines.
type Evidence struct {
	File       string `json:"file"`
	LineStart  int    `json:"lineStart"`
	LineEnd    int    `json:"lineEnd"`
	Confidence string `json:"confidence"`
}

// Finding is a single ShipCheck result. Secret values are never stored; only
// a redacted marker and a pointer to the location are kept.
type Finding struct {
	ID          string   `json:"id"`
	Category    Category  `json:"category"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Severity    Severity  `json:"severity"`
	Confidence  Confidence `json:"confidence"`
	File        string   `json:"file,omitempty"`
	LineStart   int      `json:"lineStart,omitempty"`
	LineEnd     int      `json:"lineEnd,omitempty"`
	Evidence    []Evidence `json:"evidence,omitempty"`
	WhyMatters  string   `json:"whyMatters"`
	Remediation string   `json:"remediation"`
	References  []string `json:"references,omitempty"`
	Suppressed  bool     `json:"suppressed,omitempty"`
	RuleID      string   `json:"ruleId"`
}

// Check is a named rule evaluation result.
type Check struct {
	RuleID   string    `json:"ruleId"`
	Name     string    `json:"name"`
	Category Category   `json:"category"`
	Status   Status     `json:"status"`
	Severity Severity   `json:"severity,omitempty"`
	Detail   string     `json:"detail,omitempty"`
	Findings []Finding   `json:"findings,omitempty"`
}
