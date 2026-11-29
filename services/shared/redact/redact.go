// Package redact scrubs potential secrets from strings before they are
// written to logs, reports, or API responses.
package redact

import (
	"math"
	"regexp"
	"strings"
)

var (
	apiKeyPattern  = regexp.MustCompile(`(?i)(api[_-]?key|secret|token|password|passwd|pwd|credential)["']?\s*[:=]\s*["']?[^\s"']+`)
	awsPattern     = regexp.MustCompile(`(AKIA[0-9A-Z]{16}|ASIA[0-9A-Z]{16})`)
	headlessPattern = regexp.MustCompile(`(sk-[A-Za-z0-9]{20,}|ghp_[A-Za-z0-9]{20,}|xox[baprs]-[A-Za-z0-9-]{10,})`)
)

// Replacer performs deterministic redaction.
type Replacer struct {
	// EntropyThreshold runs a simple entropy check on values; 0 disables.
	EntropyThreshold float64
}

// String replaces known secret patterns and high-entropy strings.
func (r *Replacer) String(s string) string {
	if s == "" {
		return s
	}
	s = apiKeyPattern.ReplaceAllString(s, "$1=***")
	s = awsPattern.ReplaceAllString(s, "AWS_KEY***")
	s = headlessPattern.ReplaceAllString(s, "TOKEN***")
	if r.EntropyThreshold > 0 {
		s = ReplaceHighEntropy(s, r.EntropyThreshold)
	}
	return s
}

// Default is a standard replacer with entropy screening enabled.
var Default = &Replacer{EntropyThreshold: 3.5}

// Redact is the package-level convenience.
func Redact(s string) string { return Default.String(s) }

// ReplaceHighEntropy finds long alphanumeric tokens with high Shannon entropy
// and replaces them, catching secrets that don't match a known format.
func ReplaceHighEntropy(s string, threshold float64) string {
	var sb strings.Builder
	var current strings.Builder
	flush := func() {
		seg := current.String()
		if len(seg) >= 16 && shannon(seg) > threshold {
			sb.WriteString("***")
		} else {
			sb.WriteString(seg)
		}
		current.Reset()
	}
	for _, r := range s {
		if isAlnum(r) {
			current.WriteRune(r)
		} else {
			flush()
			sb.WriteRune(r)
		}
	}
	flush()
	return sb.String()
}

func isAlnum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

// shannon computes Shannon entropy (0-8) of a string.
func shannon(s string) float64 {
	if s == "" {
		return 0
	}
	freq := make(map[rune]int)
	for _, r := range s {
		freq[r]++
	}
	var h float64
	n := float64(len(s))
	for _, c := range freq {
		p := float64(c) / n
		h -= p * math.Log2(p)
	}
	return h
}
