package main

import (
	"context"

	"github.com/devlens/codeanalysis/analyzers"
	"github.com/devlens/shared/ir"
)

// analyzerResult is the combined output of all analyzers.
type analyzerResult struct {
	Components    []ir.Component
	Dependencies  []ir.Dependency
	APIEndpoints  []ir.APIEndpoint
	Databases     []ir.DatabaseIntegration
	Messaging     []ir.MessagingIntegration
	Infra         []ir.Infrastructure
	InfraResources []ir.InfraResource
	Unsupported   []ir.Unsupported
}

// runAnalyzers groups files by language and runs every matching analyzer.
// It streams file content through the Reader so memory stays bounded.
func (s *Service) runAnalyzers(ctx context.Context, r analyzers.Reader, files []manifestFile) analyzerResult {
	var out analyzerResult

	// Cap the number of files we parse to prevent resource exhaustion.
	const maxParseFiles = 2000
	parsed := 0

	for _, f := range files {
		if f.Symlink {
			continue
		}
		matches := analyzers.ForFile(f.Path)
		if len(matches) == 0 {
			continue
		}
		if parsed >= maxParseFiles {
			out.Unsupported = append(out.Unsupported, ir.Unsupported{
				Kind: "file", Note: "parse limit reached; file skipped", Path: f.Path, Reason: "limit",
			})
			continue
		}

		content, err := r.Read(ctx, f.Path)
		if err != nil {
			out.Unsupported = append(out.Unsupported, ir.Unsupported{
				Kind: "file", Note: "read failed: " + err.Error(), Path: f.Path, Reason: "read_error",
			})
			continue
		}

		for _, a := range matches {
			res, err := a.Analyze(ctx, r, []analyzers.FileContent{{Path: f.Path, Content: content}})
			if err != nil {
				continue
			}
			out.Components = append(out.Components, res.Components...)
			out.Dependencies = append(out.Dependencies, res.Dependencies...)
			out.APIEndpoints = append(out.APIEndpoints, res.APIEndpoints...)
			out.Databases = append(out.Databases, res.Databases...)
			out.Messaging = append(out.Messaging, res.Messaging...)
			out.Infra = append(out.Infra, res.Infra...)
			out.InfraResources = append(out.InfraResources, res.InfraResources...)
			out.Unsupported = append(out.Unsupported, res.Unsupported...)
		}
		parsed++
	}
	return out
}
