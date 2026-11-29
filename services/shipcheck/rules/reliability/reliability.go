// Package reliability implements deterministic reliability/resilience readiness
// rules. Each rule inspects code and config and only reports what is
// evidenced. Missing evidence is reported as UNKNOWN, never PASS.
package reliability

import (
	"context"
	"regexp"
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/shipcheck/findings"
	"github.com/devlens/shipcheck/rules"
)

// FileRule is a rule that scans a set of files by path/extension matching and
// optional content pattern. It is used for reliability checks that depend on
// the presence/absence of certain configuration.
type FileRule struct {
	id         string
	name       string
	severity   findings.Severity
	confidence findings.Confidence
	matchExt   []string
	matchName  []string
	checkRe    *regexp.Regexp
	// presentOnly: if true, require the pattern to be present in a matched file
	// for the check to PASS; otherwise presence is a FAIL.
	presentOnly bool
	why         string
	remediate   string
	refs        []string
}

func (r *FileRule) ID() string                         { return r.id }
func (r *FileRule) Name() string                       { return r.name }
func (r *FileRule) Category() findings.Category        { return findings.CategoryReliability }
func (r *FileRule) DefaultSeverity() findings.Severity { return r.severity }

func (r *FileRule) matches(path string) bool {
	lower := strings.ToLower(path)
	if len(r.matchExt) > 0 {
		sawExt := false
		for _, e := range r.matchExt {
			if strings.HasSuffix(lower, e) {
				sawExt = true
				break
			}
		}
		if !sawExt {
			return false
		}
	}
	if len(r.matchName) > 0 {
		sawName := false
		for _, n := range r.matchName {
			if strings.Contains(lower, n) {
				sawName = true
				break
			}
		}
		if !sawName {
			return false
		}
	}
	return true
}

func (r *FileRule) Evaluate(ctx context.Context, env *ir.Envelope, files rules.FileReader) findings.Check {
	check := findings.Check{RuleID: r.ID(), Name: r.Name(), Category: r.Category(), Status: findings.StatusUnknown}

	matchedAny := false
	readAny := false
	present := false
	for _, comp := range env.Components {
		if comp.Path == "" || !r.matches(comp.Path) {
			continue
		}
		matchedAny = true
		content, err := files.Read(ctx, comp.Path)
		if err != nil {
			continue
		}
		readAny = true
		if r.checkRe == nil {
			present = true
			continue
		}
		if r.checkRe.Match(content) {
			present = true
			check.Findings = append(check.Findings, findings.Finding{
				ID:          r.id + "-" + comp.Path,
				Category:    findings.CategoryReliability,
				Title:       r.name,
				Description: r.name + ". Evidence was found in " + comp.Path + ".",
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
				References:  r.refs,
				RuleID:      r.id,
			})
		}
	}

	// If no files matched the target shape, or none could be read, we cannot
	// conclude anything: the check is UNKNOWN (never PASS on missing data).
	if !matchedAny || !readAny {
		check.Status = findings.StatusUnknown
		check.Detail = "no relevant files could be evaluated"
		return check
	}

	switch {
	case r.presentOnly && present:
		check.Status = findings.StatusPass
	case r.presentOnly && !present:
		check.Status = findings.StatusFail
		if len(check.Findings) == 0 {
			check.Findings = append(check.Findings, findings.Finding{
				ID: r.id + "-missing", Category: findings.CategoryReliability,
				Title: r.name, Description: r.name + ". The expected configuration was not found.",
				Severity: r.severity, Confidence: r.confidence,
				WhyMatters: r.why, Remediation: r.remediate, RuleID: r.id,
			})
		}
	case !r.presentOnly && present:
		check.Status = findings.StatusFail
	default:
		check.Status = findings.StatusPass
	}
	return check
}

var ruleset = []*FileRule{
	{
		id: "rel/timeouts/v1", name: "HTTP clients configured without request timeouts",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java", ".rb"},
		checkRe:     regexp.MustCompile(`(?i)(timeout|Timeout|setConnectTimeout|RequestTimeout)\s*[:=]\s*\d+`),
		presentOnly: false,
		why:         "Requests without timeouts can hang forever, exhausting connections and degrading the system.",
		remediate:   "Always set connect/read/write timeouts on HTTP clients and outbound calls.",
	},
	{
		id: "rel/retry-loop/v1", name: "Retry loop without backoff or bound",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java", ".rb"},
		checkRe:     regexp.MustCompile(`(?i)for\s*\{[^}]*retry|while\s*\(?[^)]*(?:retry|again)|Retry\s*[:=]\s*(?:true|2|[3-9])`),
		presentOnly: false,
		why:         "Unbounded or tight retry loops cause thundering herds and mask real failures.",
		remediate:   "Use exponential backoff with jitter and a maximum retry count and circuit breaking.",
	},
	{
		id: "rel/graceful-shutdown/v1", name: "Missing graceful shutdown handling",
		severity: findings.SeverityMedium, confidence: findings.ConfidencePotential,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java"},
		checkRe:     regexp.MustCompile(`(?i)(SIGTERM|signal.Notify|graceful|shutdown|close\(|app.listen|run\(|server\.stop|atexit|on_exit)`),
		presentOnly: true,
		why:         "Without graceful shutdown, in-flight work is dropped and state may be corrupted on deploy/restart.",
		remediate:   "Handle termination signals, drain in-flight requests, and allow a bounded drain window.",
	},
	{
		id: "rel/health-check/v1", name: "Missing health/readiness endpoint configuration",
		severity: findings.SeverityMedium, confidence: findings.ConfidencePotential,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java"},
		checkRe:     regexp.MustCompile(`(?i)(/healthz|/readyz|/health|/readiness|health_check|healthcheck|readinessProbe|livenessProbe)`),
		presentOnly: true,
		why:         "Health and readiness probes are required for orchestrators to restart and load-balance correctly.",
		remediate:   "Expose /healthz (liveness) and /readyz (readiness) and wire them into deployment probes.",
	},
	{
		id: "rel/db-pool/v1", name: "Missing database connection pool limits",
		severity: findings.SeverityLow, confidence: findings.ConfidencePotential,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java"},
		checkRe:     regexp.MustCompile(`(?i)(SetMaxOpenConns|pool_size|max_connections|connectionLimit|maxPoolSize|pool.max|maximumPoolSize)`),
		presentOnly: true,
		why:         "Unbounded connection pools exhaust database resources and cause cascading failures.",
		remediate:   "Cap pool size (max open/idle, lifetime) appropriate to the workload and DB capacity.",
	},
	{
		id: "rel/bounded-queue/v1", name: "Missing bounded queue/message consumption",
		severity: findings.SeverityLow, confidence: findings.ConfidencePotential,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java"},
		checkRe:     regexp.MustCompile(`(?i)(chan\s+\w+\s+\d+|Queue\(\d+|buffered|capacity|max_queue|prefetch_count|prefetch)`),
		presentOnly: true,
		why:         "Unbounded queues grow without limit and can take down the service under load.",
		remediate:   "Bound queue sizes and apply backpressure to producers.",
	},
}

func init() {
	for _, r := range ruleset {
		rules.Register(r)
	}
}
