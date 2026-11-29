package analyzers

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/devlens/shared/ir"
)

// JavaAnalyzer extracts Spring Boot components and endpoints.
// It uses lightweight regex/structural detection (no JDT or tree-sitter
// dependency) and marks confidence accordingly.
type JavaAnalyzer struct{}

var (
	springControllerRe = regexp.MustCompile(`(?im)@RestController|@Controller`)
	serviceRe         = regexp.MustCompile(`(?im)@Service`)
	repositoryRe       = regexp.MustCompile(`(?im)@Repository`)
	entityRe          = regexp.MustCompile(`(?im)@Entity`)
	mappingRe         = regexp.MustCompile(`@(?:Get|Post|Put|Delete|Patch|Request)Mapping\(\s*"?([^"\)]*)"?\s*\)`)
	autowiredRe        = regexp.MustCompile(`(?im)@Autowired`)
	dependencyRe       = regexp.MustCompile(`(?m)^\s*private\s+([A-Z][A-Za-z0-9]*)\s+([a-z][A-Za-z0-9]*)\s*;`)
)

func init() { Register(&JavaAnalyzer{}) }

func (a *JavaAnalyzer) Name() string { return "java-spring" }
func (a *JavaAnalyzer) Languages() []string { return []string{"Java"} }
func (a *JavaAnalyzer) CanAnalyze(path string) bool { return strings.EqualFold(filepath.Ext(path), ".java") }

func (a *JavaAnalyzer) Analyze(ctx context.Context, r Reader, files []FileContent) (*Result, error) {
	res := &Result{}
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		a.analyzeFile(f, res)
	}
	return res, nil
}

func (a *JavaAnalyzer) analyzeFile(f FileContent, res *Result) {
	content := string(f.Content)
	className := classNameFromJava(content)
	if className == "" {
		// Could not reliably identify a class; record as unsupported.
		res.Unsupported = append(res.Unsupported, ir.Unsupported{
			Kind: "component", Note: "could not identify Java class", Path: f.Path, Reason: "not_implemented",
		})
		return
	}

	compID := "java:" + className
	ctype := "package"
	framework := ""
	confidence := "high"

	switch {
	case springControllerRe.MatchString(content):
		ctype, framework = "controller", "Spring Boot"
	case serviceRe.MatchString(content):
		ctype, framework = "service", "Spring"
	case repositoryRe.MatchString(content):
		ctype, framework = "library", "Spring Data"
	case entityRe.MatchString(content):
		ctype, framework = "entity", "JPA"
	}

	res.Components = append(res.Components, ir.Component{
		ID: compID, Type: ctype, Name: className, Language: "Java", Framework: framework,
		Path: f.Path, Confidence: confidence,
		SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: confidence, Method: "discovered"}},
	})

	// Dependencies: @Autowired fields are naive DI references.
	for _, m := range autowiredRe.FindAllIndex([]byte(content), -1) {
		_ = m
	}
	for _, dep := range dependencyRe.FindAllStringSubmatch(content, -1) {
		if len(dep) >= 3 {
			res.Dependencies = append(res.Dependencies, ir.Dependency{
				ID: compID + ":dep:" + dep[2], Kind: "import", From: compID, To: "java:" + dep[1],
				Confidence: "low",
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "low", Method: "heuristic"}},
			})
		}
	}

	// API endpoints from Spring mapping annotations.
	for _, m := range mappingRe.FindAllStringSubmatch(content, -1) {
		if len(m) >= 2 {
			method := "GET"
			// Determine HTTP method by which annotation matched.
			switch {
			case strings.Contains(m[0], "@GetMapping"):
				method = "GET"
			case strings.Contains(m[0], "@PostMapping"):
				method = "POST"
			case strings.Contains(m[0], "@PutMapping"):
				method = "PUT"
			case strings.Contains(m[0], "@DeleteMapping"):
				method = "DELETE"
			case strings.Contains(m[0], "@PatchMapping"):
				method = "PATCH"
			}
			res.APIEndpoints = append(res.APIEndpoints, ir.APIEndpoint{
				ID: compID + ":route:" + m[1], ComponentID: compID,
				Method: method, Path: m[1], HandlerFile: f.Path, HandlerLine: 1,
				Framework: "Spring Boot", Producer: true, Confidence: "medium",
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "medium", Method: "inferred"}},
			})
		}
	}
}

func classNameFromJava(content string) string {
	re := regexp.MustCompile(`(?m)^\s*public\s+(?:final\s+)?class\s+([A-Z][A-Za-z0-9]*)`)
	if m := re.FindStringSubmatch(content); len(m) >= 2 {
		return m[1]
	}
	if m := regexp.MustCompile(`(?m)^\s*public\s+interface\s+([A-Z][A-Za-z0-9]*)`).FindStringSubmatch(content); len(m) >= 2 {
		return m[1]
	}
	return ""
}
