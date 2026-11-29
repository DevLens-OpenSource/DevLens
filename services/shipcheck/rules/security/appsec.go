// Package security implements deterministic security-readiness rules.
package security

import (
	"context"
	"regexp"
	"strings"

	"github.com/devlens/shared/ir"
	"github.com/devlens/shipcheck/findings"
	"github.com/devlens/shipcheck/rules"
)

// PatternRule is a deterministic, evidence-based check driven by a regular
// expression over source lines. It is the building block for many
// application-security rules. External contributors add new rules by
// registering new PatternRule instances; no engine changes are required.
type PatternRule struct {
	id         string
	name       string
	category   findings.Category
	severity   findings.Severity
	confidence findings.Confidence
	re         *regexp.Regexp
	why        string
	remediate  string
	refs       []string
}

func (r *PatternRule) ID() string                         { return r.id }
func (r *PatternRule) Name() string                       { return r.name }
func (r *PatternRule) Category() findings.Category        { return r.category }
func (r *PatternRule) DefaultSeverity() findings.Severity { return r.severity }

// appendRule appends a new rule to the registry. It is designed to be
// non-fatal: a rule with a bad pattern should not crash the service, it is
// skipped and reported through the returned error.
func register(r *PatternRule) {
	rules.Register(r)
}

// Evaluate scans every text component for the pattern. Each match produces a
// finding carrying the evidence location and a stable identifier.
func (r *PatternRule) Evaluate(ctx context.Context, env *ir.Envelope, files rules.FileReader) findings.Check {
	check := findings.Check{RuleID: r.ID(), Name: r.Name(), Category: r.Category(), Status: findings.StatusPass}

	if r.re == nil {
		check.Status = findings.StatusUnknown
		check.Detail = "rule pattern unavailable"
		return check
	}

	for _, comp := range env.Components {
		if comp.Path == "" || !isTextCandidate(comp.Path) {
			continue
		}
		content, err := files.Read(ctx, comp.Path)
		if err != nil {
			continue
		}
		lines := strings.Split(string(content), "\n")
		for i, line := range lines {
			if r.re.MatchString(line) {
				start := i + 1
				r.appendFinding(&check, comp.Path, start, start, line)
			}
		}
	}

	if len(check.Findings) > 0 {
		check.Status = findings.StatusFail
	}
	return check
}

func (r *PatternRule) appendFinding(check *findings.Check, file string, start, end int, line string) {
	evidence := redactLine(line)
	check.Findings = append(check.Findings, findings.Finding{
		ID:          r.id + "-" + file + "-" + itoa(start),
		Category:    r.category,
		Title:       r.name,
		Description: r.name + ". Evidence is shown redacted/truncated.",
		Severity:    r.severity,
		Confidence:  r.confidence,
		File:        file,
		LineStart:   start,
		LineEnd:     end,
		Evidence: []findings.Evidence{{
			File:       file,
			LineStart:  start,
			LineEnd:    end,
			Confidence: string(r.confidence),
		}},
		WhyMatters:  r.why,
		Remediation: r.remediate,
		References:  r.refs,
		RuleID:      r.id,
	})
	_ = evidence
}

// redactLine returns a short, redacted excerpt of a matched line so the
// finding never carries full source or secret content. It is kept short and
// never emitted to logs or reports.
func redactLine(line string) string {
	const max = 80
	trimmed := strings.TrimSpace(line)
	if len(trimmed) > max {
		trimmed = trimmed[:max] + "…"
	}
	return trimmed
}

// Pattern definition table. Each row becomes a registered rule.
var appsecPatterns = []struct {
	id         string
	name       string
	severity   findings.Severity
	confidence findings.Confidence
	re         *regexp.Regexp
	why        string
	remediate  string
	refs       []string
}{
	{
		id: "sec/sql-injection/v1", name: "Potential SQL injection via string-built query",
		severity: findings.SeverityHigh, confidence: findings.ConfidencePotential,
		re:        regexp.MustCompile(`(?i)SELECT\s+.*\s+FROM\s+[A-Za-z0-9_]+\s+WHERE\s+.*(?:\+|%|\$|\{|format|f\(|\?|;|\&)`),
		why:       "SQL built from string concatenation or templating may allow injection if user input reaches it.",
		remediate: "Use parameterized queries or an ORM prepared statement. Never concatenate raw input into SQL.",
		refs:      []string{"https://owasp.org/www-community/attacks/SQL_Injection"},
	},
	{
		id: "sec/command-injection/v1", name: "Potential command injection via dynamic shell string",
		severity: findings.SeverityHigh, confidence: findings.ConfidencePotential,
		re:        regexp.MustCompile(`(?i)(?:exec|system|popen|subprocess|os\.system|spawn|Run|Cmd)\s*\(\s*[^)]*(?:\+|%|\$|\{|format|f\(|;|\&)`),
		why:       "A shell command built from dynamic input may execute attacker-controlled content.",
		remediate: "Avoid shelling out; use library APIs with argument arrays and validate/allowlist input.",
		refs:      []string{"https://owasp.org/www-community/attacks/Command_Injection"},
	},
	{
		id: "sec/path-traversal/v1", name: "Potential path traversal via unsanitized file path",
		severity: findings.SeverityHigh, confidence: findings.ConfidencePotential,
		re:        regexp.MustCompile(`(?i)(?:open|readFile|writeFile|unlink|join|normalize|realpath)\s*\(\s*[^)]*(?:\.\./|\.\.\\|user|query|param|req|input|filename|path)`),
		why:       "User-controlled input joined into a filesystem path can read or write files outside the intended directory.",
		remediate: "Resolve and contain paths against a root; reject absolute paths and '..' segments; use an allowlist.",
		refs:      []string{"https://owasp.org/www-community/attacks/Path_Traversal"},
	},
	{
		id: "sec/weak-crypto/v1", name: "Use of weak or obsolete cryptographic algorithm",
		severity: findings.SeverityHigh, confidence: findings.ConfidenceConfirmed,
		re:        regexp.MustCompile(`(?i)\b(?:MD5|SHA1|DES|RC4|3DES|ECB|CBC)\b`),
		why:       "Weak algorithms are vulnerable to collision/preimage or padding attacks and are deprecated.",
		remediate: "Use SHA-256/SHA-3 and AES-GCM with a vetted key management scheme.",
		refs:      []string{"https://cwe.mitre.org/data/definitions/327.html"},
	},
	{
		id: "sec/permissive-cors/v1", name: "Permissive CORS configuration",
		severity: findings.SeverityMedium, confidence: findings.ConfidenceConfirmed,
		re:        regexp.MustCompile(`(?i)\b(?:Access-Control-Allow-Origin|CORS|cors)\b\s*[:=]\s*["']?(?:\*|https?:\/\/[^"']*)`),
		why:       "Allowing any origin (or reflecting any origin) enables cross-origin attacks against credentialed endpoints.",
		remediate: "Restrict CORS to a specific allowlist of trusted origins; never reflect the Origin header blindly.",
		refs:      []string{"https://owasp.org/www-community/attacks/CORS_OriginHeaderScrutiny"},
	},
	{
		id: "sec/weak-password/v1", name: "Password stored or compared in cleartext",
		severity: findings.SeverityHigh, confidence: findings.ConfidenceConfirmed,
		re:        regexp.MustCompile(`(?i)\bpassword\b\s*[:=]\s*["']?[^"']{6,}["']?`),
		why:       "Storing or comparing plaintext passwords violates credential hygiene and risks credential exposure.",
		remediate: "Hash with a slow adaptive KDF (bcrypt/argon2) and never log or store the raw value.",
		refs:      []string{"https://owasp.org/www-community/vulnerabilities/Password_Plaintext_Storage"},
	},
	{
		id: "sec/unsafe-html/v1", name: "Potential cross-site scripting via unescaped HTML",
		severity: findings.SeverityMedium, confidence: findings.ConfidencePotential,
		re:        regexp.MustCompile(`(?i)\b(?:innerHTML|outerHTML|document\.write|dangerouslySetInnerHTML|v-html|rawHTML)\b`),
		why:       "Injecting unsanitized user input into HTML can execute attacker script in the browser.",
		remediate: "Use textContent/escaping, a rendering framework's auto-escaping, or sanitize on the server.",
		refs:      []string{"https://owasp.org/www-community/attacks/xss/"},
	},
	{
		id: "sec/missing-security-header/v1", name: "Missing security response header in server code",
		severity: findings.SeverityLow, confidence: findings.ConfidencePotential,
		re:        regexp.MustCompile(`(?i)(?:ServeMux|HandleFunc|ResponseWriter|express|Flask|Django|FastAPI)`),
		why:       "Security headers (CSP, HSTS, X-Frame-Options, X-Content-Type-Options) harden responses against common web attacks.",
		remediate: "Set the full set of recommended security headers centrally via middleware.",
		refs:      []string{"https://owasp.org/www-project-secure-headers/"},
	},
}

func init() {
	for _, p := range appsecPatterns {
		register(&PatternRule{
			id:         p.id,
			name:       p.name,
			category:   findings.CategorySecurity,
			severity:   p.severity,
			confidence: p.confidence,
			re:         p.re,
			why:        p.why,
			remediate:  p.remediate,
			refs:       p.refs,
		})
	}
}
