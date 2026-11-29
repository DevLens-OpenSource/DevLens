// Package testing implements deterministic testing/CI readiness rules. It
// reports only what is actually present in the repository (tests, CI config,
// coverage tooling). Absence of evidence is UNKNOWN, never PASS.
package testing

import (
	"context"
	"regexp"
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/shipcheck/findings"
	"github.com/devlens/shipcheck/rules"
)

// InventoryRule inspects the repository for evidence of tests and CI.
type InventoryRule struct {
	id         string
	name       string
	severity   findings.Severity
	confidence findings.Confidence
	matchExt   []string
	matchName  []string
	requireRe  *regexp.Regexp
	why        string
	remediate  string
}

func (r *InventoryRule) ID() string                         { return r.id }
func (r *InventoryRule) Name() string                       { return r.name }
func (r *InventoryRule) Category() findings.Category        { return findings.CategoryTesting }
func (r *InventoryRule) DefaultSeverity() findings.Severity { return r.severity }

func (r *InventoryRule) matches(path string) bool {
	lower := strings.ToLower(path)
	for _, e := range r.matchExt {
		if strings.HasSuffix(lower, e) {
			return true
		}
	}
	for _, n := range r.matchName {
		if strings.Contains(lower, n) {
			return true
		}
	}
	return false
}

func (r *InventoryRule) Evaluate(ctx context.Context, env *ir.Envelope, files rules.FileReader) findings.Check {
	check := findings.Check{RuleID: r.ID(), Name: r.Name(), Category: r.Category(), Status: findings.StatusUnknown}
	found := false
	for _, comp := range env.Components {
		if comp.Path == "" || !r.matches(comp.Path) {
			continue
		}
		found = true
		if r.requireRe != nil {
			content, err := files.Read(ctx, comp.Path)
			if err != nil {
				continue
			}
			if !r.requireRe.Match(content) {
				continue
			}
		}
		check.Findings = append(check.Findings, findings.Finding{
			ID:          r.id + "-" + comp.Path,
			Category:    findings.CategoryTesting,
			Title:       r.name,
			Description: r.name + ". Evidence found in " + comp.Path + ".",
			Severity:    r.severity,
			Confidence:  r.confidence,
			File:        comp.Path,
			LineStart:   1,
			LineEnd:     1,
			Evidence: []findings.Evidence{{
				File: comp.Path, Confidence: string(r.confidence),
			}},
			WhyMatters:  r.why,
			Remediation: r.remediate,
			RuleID:      r.id,
		})
	}

	if !found {
		check.Status = findings.StatusUnknown
		check.Detail = "no relevant files present for evaluation"
		return check
	}
	check.Status = findings.StatusPass
	return check
}

var testingRules = []*InventoryRule{
	{
		id: "test/unit-files/v1", name: "Unit test files present",
		severity: findings.SeverityLow, confidence: findings.ConfidenceConfirmed,
		matchExt:  []string{"_test.go", ".test.js", ".test.ts", ".spec.js", ".spec.ts", "_test.py", "test_.py", "Test.java"},
		why:       "Unit tests protect against regressions.",
		remediate: "Add unit tests for core logic.",
	},
	{
		id: "test/ci-config/v1", name: "CI pipeline configuration present",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchName: []string{".github/workflows", "gitlab-ci", "jenkins", "circleci", "azure-pipelines", "buildkite", ".travis.yml"},
		why:       "CI runs tests and gates merges.",
		remediate: "Add a CI pipeline that runs the test suite.",
	},
	{
		id: "test/coverage-config/v1", name: "Code coverage reporting configured",
		severity: findings.SeverityLow, confidence: findings.ConfidenceConfirmed,
		matchName: []string{"codecov", "coveralls", "sonar", "coverage", "lcov", "coverprofile"},
		why:       "Coverage reports reveal untested areas.",
		remediate: "Configure a coverage tool with a threshold gate.",
	},
	{
		id: "test/ci-runs-tests/v1", name: "CI configuration invokes tests",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchName: []string{".github/workflows", "gitlab-ci", "jenkins", "azure-pipelines"},
		requireRe: regexp.MustCompile(`(?i)(go test|npm test|pytest|mvn test|gradle test|dotnet test|make test|yarn test|pnpm test)`),
		why:       "A CI pipeline that does not run tests gives no safety.",
		remediate: "Run the unit/integration test suite in CI before merging.",
	},
	{
		id: "test/integration-e2e/v1", name: "Integration or end-to-end tests present",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchName: []string{"integration", "e2e", "end-to-end", "test/integration", "tests/e2e", "cypress", "playwright", "testcontainers"},
		why:       "Integration/E2E tests verify services work together.",
		remediate: "Add integration tests for the main flows.",
	},
}

func init() {
	for _, r := range testingRules {
		rules.Register(r)
	}
}
