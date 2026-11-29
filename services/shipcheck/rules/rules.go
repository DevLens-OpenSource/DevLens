// Package rules defines the extensible ShipCheck rule engine. Rules are
// deterministic, versioned, evidence-based checks over an IR envelope plus
// safe file access. External contributors add rules by implementing Rule and
// calling Register; the core engine never needs modification.
package rules

import (
	"context"

	"github.com/devlens/shared/ir"
	"github.com/devlens/shipcheck/findings"
)

// FileReader provides safe, bounded file content access within a repository.
// It mirrors the codeanalysis Reader contract.
type FileReader interface {
	Read(ctx context.Context, path string) ([]byte, error)
}

// Rule is a deterministic ShipCheck check.
type Rule interface {
	// ID is a stable, versioned rule identifier (e.g. "sec/hardcoded-secret/v1").
	ID() string
	// Name is a human-readable title.
	Name() string
	// Category is the assessment category.
	Category() findings.Category
	// DefaultSeverity is the baseline severity for findings this rule emits.
	DefaultSeverity() findings.Severity
	// Evaluate runs the rule over the IR and optional file reader. It must be
	// deterministic and never make network calls or execute repository code.
	Evaluate(ctx context.Context, env *ir.Envelope, files FileReader) findings.Check
}

// Registry holds all registered rules.
var Registry []Rule

// Register adds a rule to the registry.
func Register(r Rule) {
	Registry = append(Registry, r)
}

// All returns a copy of all rules.
func All() []Rule {
	out := make([]Rule, len(Registry))
	copy(out, Registry)
	return out
}

// ForCategory returns rules in a category.
func ForCategory(c findings.Category) []Rule {
	var out []Rule
	for _, r := range Registry {
		if r.Category() == c {
			out = append(out, r)
		}
	}
	return out
}
