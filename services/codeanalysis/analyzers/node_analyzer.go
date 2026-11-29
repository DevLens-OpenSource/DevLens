package analyzers

import (
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/devlens/shared/ir"
)

// NodeAnalyzer extracts modules, imports, package.json metadata, and
// Express route registrations from JavaScript/TypeScript.
type NodeAnalyzer struct{}

var (
	esmRe = regexp.MustCompile(`(?m)^\s*import\s+(?:[^"']+\s+from\s+)?["']([^"']+)["']`)
	cjsRe = regexp.MustCompile(`(?m)^\s*(?:const|let|var)\s+[^=]+=\s*require\(\s*["']([^"']+)["']\s*\)`)
	expressRouteRe = regexp.MustCompile(`(?m)(?:app|router)\.(get|post|put|delete|patch|use)\(\s*["']([^"']+)["']`)
)

func init() { Register(&NodeAnalyzer{}) }

func (a *NodeAnalyzer) Name() string { return "node" }
func (a *NodeAnalyzer) Languages() []string { return []string{"JavaScript", "TypeScript"} }
func (a *NodeAnalyzer) CanAnalyze(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".js" || ext == ".mjs" || ext == ".cjs" || ext == ".ts" || ext == ".tsx" || ext == ".jsx" || filepath.Base(path) == "package.json"
}

func (a *NodeAnalyzer) Analyze(ctx context.Context, r Reader, files []FileContent) (*Result, error) {
	res := &Result{}
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if filepath.Base(f.Path) == "package.json" {
			a.analyzePackageJSON(f, res)
			continue
		}
		a.analyzeFile(f, res)
	}
	return res, nil
}

func (a *NodeAnalyzer) analyzeFile(f FileContent, res *Result) {
	content := string(f.Content)
	moduleID := "node:" + f.Path

	res.Components = append(res.Components, ir.Component{
		ID: moduleID, Type: "module", Name: filepath.Base(f.Path), Language: "JavaScript",
		Path: f.Path, Confidence: "high",
		SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
	})

	for _, m := range esmRe.FindAllStringSubmatch(content, -1) {
		if len(m) >= 2 {
			res.Dependencies = append(res.Dependencies, ir.Dependency{
				ID: moduleID + ":imp:" + m[1], Kind: "import", From: moduleID, To: "node:" + m[1],
				Confidence: "high",
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
			})
		}
	}
	for _, m := range cjsRe.FindAllStringSubmatch(content, -1) {
		if len(m) >= 2 {
			res.Dependencies = append(res.Dependencies, ir.Dependency{
				ID: moduleID + ":require:" + m[1], Kind: "import", From: moduleID, To: "node:" + m[1],
				Confidence: "high",
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
			})
		}
	}

	for _, m := range expressRouteRe.FindAllStringSubmatch(content, -1) {
		if len(m) >= 3 {
			res.APIEndpoints = append(res.APIEndpoints, ir.APIEndpoint{
				ID: moduleID + ":route:" + m[2], ComponentID: moduleID,
				Method: strings.ToUpper(m[1]), Path: m[2], HandlerFile: f.Path, HandlerLine: 1,
				Framework: "Express", Producer: true, Confidence: "medium",
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "medium", Method: "inferred"}},
			})
		}
	}
}

func (a *NodeAnalyzer) analyzePackageJSON(f FileContent, res *Result) {
	var pkg struct {
		Name         string            `json:"name"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(f.Content, &pkg); err != nil {
		res.Unsupported = append(res.Unsupported, ir.Unsupported{Kind: "component", Note: "invalid package.json", Path: f.Path, Reason: "parse_error"})
		return
	}
	if pkg.Name == "" {
		return
	}

	pkgComponent := ir.Component{
		ID: "node:pkg:" + pkg.Name, Type: "package", Name: pkg.Name, Language: "JavaScript",
		Path: f.Path, Confidence: "high",
		SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
	}
	res.Components = append(res.Components, pkgComponent)

	for dep := range pkg.Dependencies {
		res.Dependencies = append(res.Dependencies, ir.Dependency{
			ID: "node:pkg:" + pkg.Name + ":dep:" + dep, Kind: "package", From: pkgComponent.ID, To: "node:" + dep,
			Confidence: "high",
			SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
		})
	}
}
