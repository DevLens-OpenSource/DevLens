package analyzers

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/devlens/shared/ir"
)

// PythonAnalyzer extracts modules, classes, imports, and Flask/FastAPI
// endpoints from Python source using lightweight structural detection.
type PythonAnalyzer struct{}

var (
	pyImportRe = regexp.MustCompile(`(?m)^\s*(?:from\s+([A-Za-z0-9_\.]+)\s+import|import\s+([A-Za-z0-9_\.]+))`)
	pyClassRe  = regexp.MustCompile(`(?m)^\s*class\s+([A-Z][A-Za-z0-9]*)`)
	pyDefRe    = regexp.MustCompile(`(?m)^\s*def\s+([a-z][A-Za-z0-9_]*)\(`)
	flaskRouteRe = regexp.MustCompile(`@[A-Za-z0-9_]*\.route\(\s*["']([^"']+)["']\s*(?:,\s*methods\s*=\s*\[?\s*["']([A-Z]+)["'])?`)
	fastAPIDecorRe = regexp.MustCompile(`@(?:app|router)\.(get|post|put|delete|patch)\(\s*["']([^"']+)["']`)
)

func init() { Register(&PythonAnalyzer{}) }

func (a *PythonAnalyzer) Name() string { return "python" }
func (a *PythonAnalyzer) Languages() []string { return []string{"Python"} }
func (a *PythonAnalyzer) CanAnalyze(path string) bool { return strings.EqualFold(filepath.Ext(path), ".py") }

func (a *PythonAnalyzer) Analyze(ctx context.Context, r Reader, files []FileContent) (*Result, error) {
	res := &Result{}
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		a.analyzeFile(f, res)
	}
	return res, nil
}

func (a *PythonAnalyzer) analyzeFile(f FileContent, res *Result) {
	content := string(f.Content)
	moduleID := "py:" + strings.TrimSuffix(filepath.Base(f.Path), filepath.Ext(f.Path))

	res.Components = append(res.Components, ir.Component{
		ID: moduleID, Type: "module", Name: filepath.Base(f.Path), Language: "Python",
		Path: f.Path, Confidence: "high",
		SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
	})

	// Imports -> dependencies.
	for _, m := range pyImportRe.FindAllStringSubmatch(content, -1) {
		var target string
		if len(m) > 1 && m[1] != "" {
			target = m[1]
		} else if len(m) > 2 {
			target = m[2]
		}
		if target != "" {
			res.Dependencies = append(res.Dependencies, ir.Dependency{
				ID: moduleID + ":imp:" + target, Kind: "import", From: moduleID, To: "py:" + target,
				Confidence: "high",
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
			})
		}
	}

	// Flask routes -> endpoints.
	for _, m := range flaskRouteRe.FindAllStringSubmatch(content, -1) {
		if len(m) >= 2 {
			path := m[1]
			method := "GET"
			if len(m) >= 3 && m[2] != "" {
				method = m[2]
			}
			res.APIEndpoints = append(res.APIEndpoints, ir.APIEndpoint{
				ID: moduleID + ":route:" + path, ComponentID: moduleID,
				Method: method, Path: path, HandlerFile: f.Path, HandlerLine: 1,
				Framework: "Flask", Producer: true, Confidence: "medium",
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "medium", Method: "inferred"}},
			})
		}
	}

	// FastAPI decorators -> endpoints.
	for _, m := range fastAPIDecorRe.FindAllStringSubmatch(content, -1) {
		if len(m) >= 3 {
			res.APIEndpoints = append(res.APIEndpoints, ir.APIEndpoint{
				ID: moduleID + ":route:" + m[2], ComponentID: moduleID,
				Method: strings.ToUpper(m[1]), Path: m[2], HandlerFile: f.Path, HandlerLine: 1,
				Framework: "FastAPI", Producer: true, Confidence: "medium",
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "medium", Method: "inferred"}},
			})
		}
	}

	// Classes -> subcomponents.
	for _, m := range pyClassRe.FindAllStringSubmatch(content, -1) {
		if len(m) >= 2 {
			res.Components = append(res.Components, ir.Component{
				ID: moduleID + ":class:" + m[1], Type: "package", Name: m[1], Language: "Python",
				Path: f.Path, Confidence: "medium",
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "medium", Method: "discovered"}},
			})
		}
	}
}
