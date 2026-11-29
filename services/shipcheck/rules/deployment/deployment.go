// Package deployment implements deterministic deployment/container/K8s
// readiness rules. It reuses IR InfraResources/Infrastructure evidence rather
// than re-parsing manifests, keeping a single source of truth.
package deployment

import (
	"context"
	"regexp"
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/shipcheck/findings"
	"github.com/devlens/shipcheck/rules"
)

// ManifestRule scans container/declarative-manifest files for evidence of
// resource requests/limits, healthchecks, image pinning, etc.
type ManifestRule struct {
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

func (r *ManifestRule) ID() string                         { return r.id }
func (r *ManifestRule) Name() string                       { return r.name }
func (r *ManifestRule) Category() findings.Category        { return findings.CategoryDeployment }
func (r *ManifestRule) DefaultSeverity() findings.Severity { return r.severity }

func (r *ManifestRule) matches(path string) bool {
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

func (r *ManifestRule) Evaluate(ctx context.Context, env *ir.Envelope, files rules.FileReader) findings.Check {
	check := findings.Check{RuleID: r.ID(), Name: r.Name(), Category: r.Category(), Status: findings.StatusUnknown}
	matchedAny := false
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
		if r.checkRe != nil && r.checkRe.Match(content) {
			present = true
			check.Findings = append(check.Findings, findings.Finding{
				ID: r.id + "-" + comp.Path, Category: findings.CategoryDeployment,
				Title: r.name, Description: r.name + ". Evidence found in " + comp.Path + ".",
				Severity: r.severity, Confidence: r.confidence,
				File: comp.Path, LineStart: 1, LineEnd: 1,
				Evidence:   []findings.Evidence{{File: comp.Path, Confidence: string(r.confidence)}},
				WhyMatters: r.why, Remediation: r.remediate,
				References: r.refs, RuleID: r.id,
			})
		}
	}

	if !matchedAny {
		check.Status = findings.StatusUnknown
		check.Detail = "no deployment manifest files present for evaluation"
		return check
	}

	switch {
	case r.presentOnly && present:
		check.Status = findings.StatusPass
	case r.presentOnly && !present:
		check.Status = findings.StatusFail
		if len(check.Findings) == 0 {
			check.Findings = append(check.Findings, findings.Finding{
				ID: r.id + "-missing", Category: findings.CategoryDeployment,
				Title: r.name, Description: r.name + ". The expected deployment configuration was not found.",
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

var deploymentRules = []*ManifestRule{
	{
		id: "dep/resources-limits/v1", name: "Container lacks resource requests/limits",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".yaml", ".yml", ".json", ".toml", ".tf"},
		matchName:   []string{"docker", "deployment", "compose", "manifest", "pod", "statefulset", "daemonset", "k8s"},
		checkRe:     regexp.MustCompile(`(?i)(resources|limits|requests)\s*[:=]\s*\{`),
		presentOnly: true,
		why:         "Without requests/limits, the scheduler cannot guarantee resources and noisy neighbors degrade service.",
		remediate:   "Declare CPU/memory requests and limits in container specs.",
	},
	{
		id: "dep/image-pin/v1", name: "Container image not pinned to a digest/version",
		severity: findings.SeverityMedium, confidence: findings.ConfidencePotential,
		matchExt:    []string{".yaml", ".yml", ".json", ".toml"},
		matchName:   []string{"docker", "deployment", "compose", "manifest"},
		checkRe:     regexp.MustCompile(`(?i)image\s*[:=]\s*["']?[^"'\s]+(:[^"'\s]+|@sha256:[0-9a-f]{64})`),
		presentOnly: false,
		why:         "Mutable image tags can change behavior without a deploy; supply-chain tampering is harder to audit.",
		remediate:   "Pin images to immutable digests or explicit, signed version tags.",
	},
	{
		id: "dep/healthcheck/v1", name: "Container config lacks healthcheck",
		severity: findings.SeverityLow, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".yaml", ".yml", ".json", ".toml"},
		matchName:   []string{"docker", "deployment", "compose", "manifest", "pod"},
		checkRe:     regexp.MustCompile(`(?i)(healthcheck|health_check|livenessProbe|readinessProbe|startupProbe)`),
		presentOnly: true,
		why:         "Healthchecks let orchestrators restart unhealthy instances and route traffic away.",
		remediate:   "Add an application healthcheck exposed to the container runtime.",
	},
	{
		id: "dep/readiness-probe/v1", name: "Deployment lacks readiness probe",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		matchExt:    []string{".yaml", ".yml"},
		matchName:   []string{"deployment", "manifest", "pod", "statefulset", "daemonset"},
		checkRe:     regexp.MustCompile(`(?i)readinessProbe`),
		presentOnly: true,
		why:         "Without a readiness probe, traffic is routed to instances that are still starting or failing.",
		remediate:   "Define a readinessProbe hitting the application's readiness endpoint.",
	},
	{
		id: "dep/secret-mgmt/v1", name: "Secrets may be inlined in deployment config",
		severity: findings.SeverityHigh, confidence: findings.ConfidencePotential,
		matchExt:    []string{".yaml", ".yml", ".json", ".toml"},
		matchName:   []string{"docker", "deployment", "compose", "manifest"},
		checkRe:     regexp.MustCompile(`(?i)(password|secret|token|api_key|apikey)\s*[:=]\s*["']?[^"'\s]{4,}`),
		presentOnly: false,
		why:         "Inline secrets in manifests leak to source control and image layers.",
		remediate:   "Use a secrets manager or K8s secrets mounted at runtime; never commit plaintext.",
	},
}

func init() {
	for _, r := range deploymentRules {
		rules.Register(r)
	}
}
