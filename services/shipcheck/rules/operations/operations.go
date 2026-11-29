// Package operations implements deterministic operational-readiness rules:
// logging, monitoring, tracing, alerting, and backup. It reports only what
// is evidenced; a missing check is UNKNOWN, never PASS.
package operations

import (
	"context"
	"regexp"
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/shipcheck/findings"
	"github.com/devlens/shipcheck/rules"
)

// OpsRule scans code/config for evidence of observability tooling.
type OpsRule struct {
	id          string
	name        string
	severity    findings.Severity
	confidence  findings.Confidence
	matchExt    []string
	matchName   []string
	checkRe     *regexp.Regexp
	presentOnly bool
	why         string
	remediate   string
	refs        []string
}

func (r *OpsRule) ID() string                         { return r.id }
func (r *OpsRule) Name() string                       { return r.name }
func (r *OpsRule) Category() findings.Category        { return findings.CategoryOperations }
func (r *OpsRule) DefaultSeverity() findings.Severity { return r.severity }

func (r *OpsRule) matches(path string) bool {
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

func (r *OpsRule) Evaluate(ctx context.Context, env *ir.Envelope, files rules.FileReader) findings.Check {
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
				ID: r.id + "-" + comp.Path, Category: findings.CategoryOperations,
				Title: r.name, Description: r.name + ". Evidence found in " + comp.Path + ".",
				Severity: r.severity, Confidence: r.confidence,
				File: comp.Path, LineStart: 1, LineEnd: 1,
				Evidence:   []findings.Evidence{{File: comp.Path, Confidence: string(r.confidence)}},
				WhyMatters: r.why, Remediation: r.remediate,
				References: r.refs, RuleID: r.id,
			})
		}
	}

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
				ID: r.id + "-missing", Category: findings.CategoryOperations,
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

var opsRules = []*OpsRule{
	{
		id: "ops/structured-logging/v1", name: "Structured logging evidence",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java"},
		checkRe:     regexp.MustCompile(`(?i)(slog|zap|logrus|structlog|pino|winston|bunyan|log4j|slf4j|NLog|Serilog)`),
		presentOnly: true,
		why:         "Structured logs are queryable and are the basis for alerting and debugging.",
		remediate:   "Adopt structured logging with key/value fields across the service.",
	},
	{
		id: "ops/log-levels/v1", name: "Configurable log level evidence",
		severity: findings.SeverityLow, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java"},
		checkRe:     regexp.MustCompile(`(?i)(LOG_LEVEL|logLevel|log_level|setLevel|Level\(|LogLevel|min_level)`),
		presentOnly: true,
		why:         "A runtime-configurable log level lets operators tune verbosity without redeploys.",
		remediate:   "Configure log level via environment/flag and document valid values.",
	},
	{
		id: "ops/correlation-ids/v1", name: "Request correlation ID propagation evidence",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java"},
		checkRe:     regexp.MustCompile(`(?i)(correlation|X-Correlation-Id|x-request-id|traceparent|request_id|requestId)`),
		presentOnly: true,
		why:         "Correlation IDs let operators trace a request across services.",
		remediate:   "Generate and propagate a correlation/trace ID through all hops.",
	},
	{
		id: "ops/metrics/v1", name: "Metrics/telemetry export evidence",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java"},
		checkRe:     regexp.MustCompile(`(?i)(prometheus|metrics|/metrics|cloudwatch|statsd|datadog|newrelic|opentelemetry|otel|micrometer|actuator)`),
		presentOnly: true,
		why:         "Metrics are required to observe health, latency, and saturation.",
		remediate:   "Expose standard metrics (request rate, latency, error rate, saturation).",
	},
	{
		id: "ops/tracing/v1", name: "Distributed tracing evidence",
		severity: findings.SeverityLow, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".go", ".py", ".js", ".ts", ".java"},
		checkRe:     regexp.MustCompile(`(?i)(opentelemetry|otel|jaeger|zipkin|datadog.*trace|aws.*xray|xray)`),
		presentOnly: true,
		why:         "Tracing reveals latency across service boundaries.",
		remediate:   "Integrate a distributed tracing SDK and propagate trace context.",
	},
	{
		id: "ops/alerting/v1", name: "Alerting configuration evidence",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".yaml", ".yml", ".json", ".toml", ".go", ".py"},
		checkRe:     regexp.MustCompile(`(?i)(alert|pagerduty|opsgenie|victorops|slack|sns|alarm|grafana.*alert)`),
		presentOnly: true,
		why:         "Without alerting, incidents are discovered by users rather than operators.",
		remediate:   "Create alerts on error rate, latency, saturation, and process downtime.",
	},
	{
		id: "ops/backup/v1", name: "Database/state backup configuration evidence",
		severity: findings.SeverityHigh, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".yaml", ".yml", ".json", ".toml", ".tf", ".go", ".py"},
		checkRe:     regexp.MustCompile(`(?i)(backup|snapshot|point-in-time|pitr|pg_dump|mysqldump|automatic_backup|retention)`),
		presentOnly: true,
		why:         "Data loss is irreversible without backups and verified restore capability.",
		remediate:   "Enable automated backups and test restores regularly.",
	},
}

func init() {
	for _, r := range opsRules {
		rules.Register(r)
	}
}
