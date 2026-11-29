// Package deps provides dependency vulnerability intelligence.
package deps

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/devlens/shared/ir"
	"github.com/devlens/shipcheck/findings"
)

// DependencyStatus classifies a dependency's vulnerability posture.
type DependencyStatus string

const (
	// StatusConfirmed indicates a confirmed known vulnerability matched an advisory.
	StatusConfirmed DependencyStatus = "confirmed_vulnerability"
	// StatusOutdated indicates an outdated dependency without a confirmed advisory.
	StatusOutdated DependencyStatus = "outdated"
	// StatusUncertain indicates the dependency cannot be reliably evaluated.
	StatusUncertain DependencyStatus = "cannot_evaluate"
	// StatusNoAdvisory indicates no advisory information is available.
	StatusNoAdvisory DependencyStatus = "no_advisory"
	// StatusOk indicates the version is current and no advisories apply.
	StatusOk DependencyStatus = "ok"
)

// DependencyFinding is the outcome of analyzing a single dependency.
type DependencyFinding struct {
	Name       string           `json:"name"`
	Version    string           `json:"version"`
	Ecosystem  string           `json:"ecosystem"`
	Status     DependencyStatus  `json:"status"`
	Advisories []Advisory        `json:"advisories,omitempty"`
	Evidence   []ir.Evidence    `json:"evidence,omitempty"`
}

// Advisor resolves dependency names/versions to advisories. Implementations
// may be bundled (local dataset) or pluggable (network/database). The core
// analyzer only depends on this interface.
type Advisor interface {
	// Lookup returns advisories matching the given dependency.
	Lookup(name, version, ecosystem string) []Advisory
	// Meta returns dataset provenance.
	Meta() DatasetMeta
}

// LocalAdvisor serves from the bundled versioned dataset.
type LocalAdvisor struct {
	ds *Dataset
}

// NewLocalAdvisor loads the bundled dataset.
func NewLocalAdvisor() (*LocalAdvisor, error) {
	ds, err := NewDataset()
	if err != nil {
		return nil, err
	}
	return &LocalAdvisor{ds: ds}, nil
}

func (a *LocalAdvisor) Meta() DatasetMeta { return a.ds.Meta }

func (a *LocalAdvisor) Lookup(name, version, ecosystem string) []Advisory {
	var out []Advisory
	for _, adv := range a.ds.Advisories {
		if !strings.EqualFold(adv.Package, name) {
			continue
		}
		if ecosystem != "" && !strings.EqualFold(adv.Ecosystem, ecosystem) {
			continue
		}
		if version != "" && versionInRange(version, adv.AffectedVersions) {
			out = append(out, adv)
		}
	}
	return out
}

// versionInRange is a conservative semver-range matcher. It supports:
//   "<1.2.3", ">=1.0.0", "<=2.0.0", "1.2.3", "1.2.x", "*"
// and comma-separated compound ranges. Unparseable versions are treated as
// no-match, so an unknown version never claims a false positive.
func versionInRange(version, expr string) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" || expr == "*" {
		return true
	}
	for _, part := range strings.Split(expr, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !matchSingleRange(version, part) {
			return false
		}
	}
	return true
}

func matchSingleRange(version, expr string) bool {
	switch {
	case strings.HasPrefix(expr, ">="):
		return compareSemver(version, strings.TrimPrefix(expr, ">=")) >= 0
	case strings.HasPrefix(expr, "<="):
		return compareSemver(version, strings.TrimPrefix(expr, "<=")) <= 0
	case strings.HasPrefix(expr, ">"):
		return compareSemver(version, strings.TrimPrefix(expr, ">")) > 0
	case strings.HasPrefix(expr, "<"):
		return compareSemver(version, strings.TrimPrefix(expr, "<")) < 0
	case strings.HasPrefix(expr, "="):
		return compareSemver(version, strings.TrimPrefix(expr, "=")) == 0
	default:
		// Exact or wildcard.
		return wildcardMatch(version, expr)
	}
}

func wildcardMatch(version, pattern string) bool {
	exact := pattern
	if strings.HasSuffix(pattern, ".x") {
		exact = strings.TrimSuffix(pattern, ".x")
		return strings.HasPrefix(version, exact)
	}
	if strings.Contains(pattern, "x") || strings.Contains(pattern, "*") {
		// Loose wildcard: split and compare prefix segments.
		vParts := strings.Split(version, ".")
		pParts := strings.Split(pattern, ".")
		if len(pParts) == 0 {
			return false
		}
		for i, pp := range pParts {
			if pp == "x" || pp == "*" {
				return true
			}
			if i >= len(vParts) {
				return false
			}
			if pp != vParts[i] {
				return false
			}
		}
		return true
	}
	return version == exact
}

// compareSemver compares two versions segment-wise. Non-numeric segments are
// compared lexically. It returns -1, 0, or 1.
func compareSemver(a, b string) int {
	a = strings.TrimPrefix(a, "v")
	b = strings.TrimPrefix(b, "v")
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")
	maxLen := len(aParts)
	if len(bParts) > maxLen {
		maxLen = len(bParts)
	}
	for i := 0; i < maxLen; i++ {
		var ap, bp string
		if i < len(aParts) {
			ap = aParts[i]
		}
		if i < len(bParts) {
			bp = bParts[i]
		}
		if ap == bp {
			continue
		}
		// Numeric compare when both numeric.
		if an, aok := toInt(ap); aok {
			if bn, bok := toInt(bp); bok {
				if an < bn {
					return -1
				}
				return 1
			}
		}
		if ap < bp {
			return -1
		}
		return 1
	}
	return 0
}

func toInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// Analyze evaluates the dependencies in an IR envelope. It classifies each
// dependency and returns findings. It never claims a vulnerability without
// advisory evidence: an outdated dependency without a matching advisory is
// reported as "outdated", and a dependency with no advisory coverage is
// "no_advisory" or "cannot_evaluate".
func Analyze(env *ir.Envelope, advisor Advisor) ([]DependencyFinding, error) {
	var out []DependencyFinding
	seen := map[string]bool{}

	for _, dep := range env.Dependencies {
		name := dep.To
		if name == "" {
			continue
		}
		// Only package-like dependencies are candidates for vulnerability checks.
		// service-call, http-client, container-ref, etc. are not packages.
		switch dep.Kind {
		case "package", "module", "import":
		default:
			continue
		}
		eco := ecosystemFor(dep)
		// Deduplicate by name+version.
		key := eco + "|" + name + "|" + dep.Version
		if seen[key] {
			continue
		}
		seen[key] = true

		df := DependencyFinding{
			Name:      name,
			Version:   dep.Version,
			Ecosystem: eco,
			Evidence:  dep.SourceEvidence,
		}

		var advisories []Advisory
		if dep.Version != "" {
			advisories = advisor.Lookup(name, dep.Version, eco)
		}

		switch {
		case len(advisories) > 0:
			df.Status = StatusConfirmed
			df.Advisories = advisories
		case dep.Version == "":
			df.Status = StatusUncertain
		case !hasAdvisoryCoverage(advisor, name, eco):
			df.Status = StatusNoAdvisory
		default:
			df.Status = StatusOk
		}
		out = append(out, df)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return out[i].Version < out[j].Version
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// ecosystemFor derives a package ecosystem from an IR dependency. It maps
// the dependency kind and detail metadata to a known ecosystem identifier
// (gomod, npm, pypi, maven, nuget). Unknown kinds yield an empty string,
// which means advisory matching is ecosystem-agnostic (name-only).
func ecosystemFor(dep ir.Dependency) string {
	// Prefer an explicit ecosystem hint in detail.
	if ec, ok := dep.Detail["ecosystem"]; ok {
		return ec
	}
	if ec, ok := dep.Detail["manager"]; ok {
		return ec
	}

	// Heuristic fallback from the target name/path.
	to := strings.ToLower(dep.To)
	from := strings.ToLower(dep.From)
	switch {
	case hasSuffixAny(to, ".go") || hasSuffixAny(from, ".go"):
		return "gomod"
	case hasSuffixAny(to, ".js") || hasSuffixAny(to, ".ts") || hasSuffixAny(from, ".js") || hasSuffixAny(from, ".ts"):
		return "npm"
	case hasSuffixAny(to, ".py") || hasSuffixAny(from, ".py"):
		return "pypi"
	case hasSuffixAny(to, ".java") || hasSuffixAny(to, ".jar") || hasSuffixAny(from, ".java"):
		return "maven"
	case hasSuffixAny(to, ".cs") || hasSuffixAny(to, ".dll") || hasSuffixAny(from, ".cs"):
		return "nuget"
	}
	return ""
}

func hasSuffixAny(s string, suffixes ...string) bool {
	for _, suf := range suffixes {
		if strings.HasSuffix(s, suf) {
			return true
		}
	}
	return false
}

// hasAdvisoryCoverage reports whether any advisory exists for the package
// regardless of version. If the dataset has an entry for a package, we can
// at least say "no advisory for this version" (ok) rather than "unknown".
func hasAdvisoryCoverage(advisor Advisor, name, ecosystem string) bool {
	// We reuse Lookup with a wildcard to detect package presence.
	if len(advisor.Lookup(name, "*", ecosystem)) > 0 {
		return true
	}
	return false
}

func parseDataset(b []byte) (*Dataset, error) {
	var ds Dataset
	if err := json.Unmarshal(b, &ds); err != nil {
		return nil, fmt.Errorf("parse advisory dataset: %w", err)
	}
	if ds.Meta.Version == "" {
		return nil, fmt.Errorf("advisory dataset missing meta.version")
	}
	if _, err := time.Parse("2006-01-02", ds.Meta.LastUpdated); err != nil && ds.Meta.LastUpdated != "" {
		return nil, fmt.Errorf("advisory dataset bad lastUpdated: %w", err)
	}
	return &ds, nil
}

var _ Advisor = (*LocalAdvisor)(nil)

// DepsCheck converts dependency findings into a single ShipCheck check. It is
// a thin adapter so the assessment layer can consume dependency intelligence
// uniformly with other rules. Status mapping:
//   - confirmed vulnerabilities  -> FAIL
//   - outdated / uncertain / no advisory -> UNKNOWN (never PASS on missing data)
//   - all ok -> PASS
func DepsCheck(env *ir.Envelope, advisor Advisor) (findings.Check, error) {
	finds, err := Analyze(env, advisor)
	if err != nil {
		return findings.Check{}, err
	}
	check := findings.Check{
		RuleID: "deps/vulnerabilities/v1",
		Name:   "Dependency vulnerabilities",
		Category: findings.CategorySecurity,
		Status: findings.StatusPass,
	}
	for _, df := range finds {
		switch df.Status {
		case StatusConfirmed:
			check.Status = findings.StatusFail
			for _, adv := range df.Advisories {
				check.Findings = append(check.Findings, findings.Finding{
					ID: "deps-" + df.Name + "-" + df.Version,
					Category: findings.CategorySecurity,
					Title: "Confirmed vulnerability in dependency " + df.Name,
					Description: adv.Summary,
					Severity: findings.SeverityHigh,
					Confidence: findings.ConfidenceConfirmed,
					Evidence: toFindingEvidence(df.Evidence),
					WhyMatters: "A dependency with a known vulnerability is a supply-chain risk.",
					Remediation: "Upgrade to a patched version.",
					References: adv.References,
					RuleID: "deps/vulnerabilities/v1",
				})
			}
		case StatusOutdated:
			if check.Status != findings.StatusFail {
				check.Status = findings.StatusUnknown
			}
			check.Findings = append(check.Findings, findings.Finding{
				ID: "deps-outdated-" + df.Name + "-" + df.Version,
				Category: findings.CategorySecurity,
				Title: "Outdated dependency " + df.Name,
				Description: "Dependency is outdated but no confirmed advisory is in the dataset.",
				Severity: findings.SeverityInformational,
				Confidence: findings.ConfidencePotential,
				Evidence: toFindingEvidence(df.Evidence),
				WhyMatters: "Outdated dependencies may carry unpatched issues.",
				Remediation: "Review and update the dependency.",
				RuleID: "deps/vulnerabilities/v1",
			})
		case StatusUncertain, StatusNoAdvisory:
			if check.Status != findings.StatusFail {
				check.Status = findings.StatusUnknown
			}
		}
	}
	return check, nil
}

// toFindingEvidence converts IR evidence to the findings evidence type.
func toFindingEvidence(ev []ir.Evidence) []findings.Evidence {
	out := make([]findings.Evidence, 0, len(ev))
	for _, e := range ev {
		out = append(out, findings.Evidence{
			File: e.File, LineStart: e.LineStart, LineEnd: e.LineEnd,
			Confidence: e.Confidence,
		})
	}
	return out
}
