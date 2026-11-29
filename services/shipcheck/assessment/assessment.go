// Package assessment computes per-category statuses and a documented weighted
// readiness score from rule checks. The methodology is explicit:
//   - A check is PASS, FAIL, UNKNOWN, or NOT_APPLICABLE.
//   - UNKNOWN checks NEVER improve the score (they are excluded from the
//     numerator and denominator of the pass ratio, and shown separately).
//   - The overall score is a weighted average of category pass ratios, where
//     only FAIL/PASS counts contribute. This is a planning heuristic, not a
//     guarantee of production safety.
package assessment

import (
	"github.com/devlens/shipcheck/findings"
)

// CategoryWeight is the documented weight of each category in the overall score.
type CategoryWeight struct {
	Category findings.Category
	Weight   float64
}

// DefaultWeights sum to 1.0 and reflect relative impact on readiness.
var DefaultWeights = []CategoryWeight{
	{findings.CategorySecurity, 0.30},
	{findings.CategoryReliability, 0.20},
	{findings.CategoryDeployment, 0.20},
	{findings.CategoryTesting, 0.15},
	{findings.CategoryOperations, 0.15},
}

// CategoryResult summarizes one category's checks.
type CategoryResult struct {
	Category findings.Category `json:"category"`
	Pass     int               `json:"pass"`
	Fail     int               `json:"fail"`
	Unknown  int               `json:"unknown"`
	NotApplicable int          `json:"notApplicable"`
	Score    float64           `json:"score"`
}

// Report is the top-level assessment result.
type Report struct {
	Categories []CategoryResult `json:"categories"`
	Overall    float64         `json:"overall"`
	Methodology string          `json:"methodology"`
	CriticalBlockers int        `json:"criticalBlockers"`
	HighFindings int           `json:"highFindings"`
}

// Evaluate converts a set of checks into category results and an overall score.
func Evaluate(checks []findings.Check, weights []CategoryWeight) Report {
	if len(weights) == 0 {
		weights = DefaultWeights
	}
	weightByCat := map[findings.Category]float64{}
	for _, w := range weights {
		weightByCat[w.Category] = w.Weight
	}

	agg := map[findings.Category]*CategoryResult{}
	var critical, high int
	for _, c := range checks {
		r := agg[c.Category]
		if r == nil {
			r = &CategoryResult{Category: c.Category}
			agg[c.Category] = r
		}
		switch c.Status {
		case findings.StatusPass:
			r.Pass++
		case findings.StatusFail:
			r.Fail++
			for _, f := range c.Findings {
				if f.Severity == findings.SeverityCritical {
					critical++
				}
				if f.Severity == findings.SeverityHigh {
					high++
				}
			}
		case findings.StatusNotApplicable:
			r.NotApplicable++
		default:
			r.Unknown++
		}
	}

	var overallNum, overallDen float64
	report := Report{Methodology: "weighted pass ratio; UNKNOWN excluded from score", CriticalBlockers: critical, HighFindings: high}
	for _, w := range weights {
		r := agg[w.Category]
		if r == nil {
			r = &CategoryResult{Category: w.Category}
		}
		den := float64(r.Pass + r.Fail)
		if den > 0 {
			r.Score = float64(r.Pass) / den
			overallNum += r.Score * w.Weight
			overallDen += w.Weight
		}
		report.Categories = append(report.Categories, *r)
	}
	if overallDen > 0 {
		report.Overall = overallNum / overallDen
	}
	return report
}
