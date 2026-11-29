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

// redactedMarker is substituted for any detected secret value. We never store
// the actual value in findings, logs, reports, or API responses.
const redactedMarker = "[REDACTED]"

var (
	// apiKeyRe matches common assignment patterns: KEY=..., KEY: ...
	apiKeyRe = regexp.MustCompile(`(?i)\b(?:api[_-]?key|secret[_-]?key|secret|token|auth[_-]?token|password|passwd|pwd|client[_-]?secret|access[_-]?key)\b\s*[:=]\s*["']?([A-Za-z0-9_\-]{12,})["']?`)

	// privateKeyRe matches PEM/DER private key blocks.
	privateKeyRe = regexp.MustCompile(`-----BEGIN (?:RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----`)

	// jwtRe matches compact JWT (three base64url segments).
	jwtRe = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)

	// connStringRe matches URLs that embed creds in userinfo (scheme://user:pass@host).
	connStringRe = regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^/\s]+:[^@\s]+@`)

	// privateKeyFileRe matches private key file extensions.
	privateKeyFileRe = regexp.MustCompile(`(?i)\.(pem|key|p12|pfx|jks|keystore|ppk|p8)\b`)
)

// HardcodedSecretRule detects likely hardcoded secrets. It never exposes the
// secret value, only a redacted marker and the file/line location.
type HardcodedSecretRule struct{}

func init() { rules.Register(&HardcodedSecretRule{}) }

func (r *HardcodedSecretRule) ID() string                         { return "sec/hardcoded-secret/v1" }
func (r *HardcodedSecretRule) Name() string                       { return "Hardcoded secret or credential" }
func (r *HardcodedSecretRule) Category() findings.Category        { return findings.CategorySecurity }
func (r *HardcodedSecretRule) DefaultSeverity() findings.Severity { return findings.SeverityHigh }

func (r *HardcodedSecretRule) Evaluate(ctx context.Context, env *ir.Envelope, files rules.FileReader) findings.Check {
	check := findings.Check{RuleID: r.ID(), Name: r.Name(), Category: r.Category(), Status: findings.StatusPass}

	// Only scan text-like files to bound work and avoid binary noise.
	for _, comp := range env.Components {
		if comp.Path == "" || !isTextCandidate(comp.Path) {
			continue
		}
		content, err := files.Read(ctx, comp.Path)
		if err != nil {
			continue
		}
		scanFile(comp.Path, content, &check)
	}

	if len(check.Findings) > 0 {
		check.Status = findings.StatusFail
	}
	return check
}

func scanFile(path string, content []byte, check *findings.Check) {
	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		lineNo := i + 1

		switch {
		case privateKeyRe.MatchString(line):
			addFinding(check, path, lineNo, lineNo, "Private key material committed", findings.ConfidenceConfirmed, redactedMarker)
		case jwtRe.MatchString(line):
			addFinding(check, path, lineNo, lineNo, "Hardcoded JWT token", findings.ConfidenceConfirmed, redactedMarker)
		case connStringRe.MatchString(line):
			addFinding(check, path, lineNo, lineNo, "Connection string with embedded credentials", findings.ConfidenceConfirmed, redactedMarker)
		default:
			if m := apiKeyRe.FindStringSubmatch(line); len(m) > 1 {
				addFinding(check, path, lineNo, lineNo, "Hardcoded secret or credential", findings.ConfidenceConfirmed, redactedMarker)
			}
		}
	}

	// Private key files by extension.
	if privateKeyFileRe.MatchString(path) {
		addFinding(check, path, 1, 1, "Private key file present in repository", findings.ConfidencePotential, redactedMarker)
	}
}

func addFinding(check *findings.Check, file string, start, end int, title string, conf findings.Confidence, _ string) {
	check.Findings = append(check.Findings, findings.Finding{
		ID:          "sec-secret-" + file + "-" + itoa(start),
		Category:    findings.CategorySecurity,
		Title:       title,
		Description: title + ". The detected value is redacted.",
		Severity:    findings.SeverityHigh,
		Confidence:  conf,
		File:        file,
		LineStart:   start,
		LineEnd:     end,
		Evidence:    []findings.Evidence{{File: file, LineStart: start, LineEnd: end, Confidence: string(conf)}},
		WhyMatters:  "Committed secrets can be used to access systems and are a leading breach vector.",
		Remediation: "Move the secret to a secrets manager / environment variable and rotate the exposed credential. Remove it from history and revoke it.",
		RuleID:      "sec/hardcoded-secret/v1",
	})
}

func isTextCandidate(path string) bool {
	l := strings.ToLower(path)
	for _, ext := range []string{".go", ".py", ".js", ".ts", ".java", ".rb", ".php", ".cs", ".c", ".cpp", ".h", ".sh", ".yml", ".yaml", ".json", ".toml", ".ini", ".env", ".xml", ".md", ".txt", ".conf", ".config", ".properties", ".tf"} {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
