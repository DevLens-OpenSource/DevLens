// Package analyzers defines the adapter interface for language/framework
// analysis and the registry. Each analyzer reads files from a repository
// and enriches an IR envelope with components, dependencies, API endpoints,
// and infrastructure resources, attaching source evidence.
package analyzers

import (
	"context"

	"github.com/devlens/shared/ir"
)

// FileContent is a handle to a single repository file's content.
type FileContent struct {
	Path    string
	Content []byte
}

// Reader provides file content by path within the repository.
type Reader interface {
	// Read returns the content of a file, or an error if unavailable.
	Read(ctx context.Context, path string) ([]byte, error)
}

// Result carries the IR enrichments produced by an analyzer.
type Result struct {
	Components   []ir.Component
	Dependencies []ir.Dependency
	APIEndpoints []ir.APIEndpoint
	Databases    []ir.DatabaseIntegration
	Messaging    []ir.MessagingIntegration
	Infra        []ir.Infrastructure
	InfraResources []ir.InfraResource
	Unsupported  []ir.Unsupported
}

// Analyzer is the interface implemented by language/framework adapters.
type Analyzer interface {
	// Name returns the analyzer identifier (e.g. "go", "java-spring").
	Name() string
	// Languages returns the languages this analyzer handles.
	Languages() []string
	// CanAnalyze reports whether the analyzer can handle the given path.
	CanAnalyze(path string) bool
	// Analyze enriches the IR result from the given files.
	Analyze(ctx context.Context, r Reader, files []FileContent) (*Result, error)
}

// Registry holds the available analyzers.
var Registry []Analyzer

// Register adds an analyzer to the registry.
func Register(a Analyzer) {
	Registry = append(Registry, a)
}

// ForFile returns analyzers that can handle a file path.
func ForFile(path string) []Analyzer {
	var out []Analyzer
	for _, a := range Registry {
		if a.CanAnalyze(path) {
			out = append(out, a)
		}
	}
	return out
}
