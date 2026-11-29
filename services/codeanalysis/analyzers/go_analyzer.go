package analyzers

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/devlens/shared/ir"
)

// GoAnalyzer extracts components, imports, API endpoints, and database
// integrations from Go source using the standard library parser.
type GoAnalyzer struct{}

func init() { Register(&GoAnalyzer{}) }

func (a *GoAnalyzer) Name() string { return "go" }
func (a *GoAnalyzer) Languages() []string { return []string{"Go"} }
func (a *GoAnalyzer) CanAnalyze(path string) bool { return strings.EqualFold(filepath.Ext(path), ".go") }

func (a *GoAnalyzer) Analyze(ctx context.Context, r Reader, files []FileContent) (*Result, error) {
	res := &Result{}
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		a.analyzeFile(f, res)
	}
	return res, nil
}

func (a *GoAnalyzer) analyzeFile(f FileContent, res *Result) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, f.Path, f.Content, parser.ParseComments)
	if err != nil {
		res.Unsupported = append(res.Unsupported, ir.Unsupported{
			Kind: "component", Note: "go parse error: " + err.Error(), Path: f.Path, Reason: "parse_error",
		})
		return
	}

	// Package = a component (module).
	pkg := node.Name.Name
	pkgID := "go:" + pkg
	pkgComp := ir.Component{
		ID: pkgID, Type: "package", Name: pkg, Language: "Go", Path: filepath.Dir(f.Path),
		Confidence: "high",
		SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
	}
	res.Components = append(res.Components, pkgComp)

	for _, imp := range node.Imports {
		if imp.Path == nil {
			continue
		}
		importPath := strings.Trim(imp.Path.Value, "\"")
		res.Dependencies = append(res.Dependencies, ir.Dependency{
			ID: f.Path + ":imp:" + importPath, Kind: "import",
			From: pkgID, To: "go:" + importPath,
			SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: fset.Position(imp.Pos()).Line, LineEnd: fset.Position(imp.End()).Line, Confidence: "high", Method: "discovered"}},
			Confidence: "high",
		})
	}

	a.walkDecls(fset, f.Path, node, pkgID, res)
}

func (a *GoAnalyzer) walkDecls(fset *token.FileSet, path string, node *ast.File, pkgID string, res *Result) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch d := n.(type) {
		case *ast.FuncDecl:
			// Detect API handlers: funcs with a handler-like signature or route registration.
			if d.Name != nil && strings.Contains(d.Name.Name, "Handler") {
				res.APIEndpoints = append(res.APIEndpoints, ir.APIEndpoint{
					ID: pkgID + ":fn:" + d.Name.Name, ComponentID: pkgID,
					Method: "GET", Path: "(handler) " + d.Name.Name,
					HandlerFile: path, HandlerLine: fset.Position(d.Pos()).Line,
					Framework: "net/http", Producer: true,
					SourceEvidence: []ir.Evidence{{File: path, LineStart: fset.Position(d.Pos()).Line, LineEnd: fset.Position(d.End()).Line, Confidence: "medium", Method: "inferred"}},
					Confidence: "medium",
				})
			}
		}
		return true
	})
}
