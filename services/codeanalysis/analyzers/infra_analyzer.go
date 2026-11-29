package analyzers

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/devlens/shared/ir"
)

// InfraAnalyzer detects Docker Compose, Dockerfile, and Kubernetes YAML
// resources and links them to the repository.
type InfraAnalyzer struct{}

var dockerfileRe = regexp.MustCompile(`(?m)^FROM\s+([^\s]+)`)

func init() { Register(&InfraAnalyzer{}) }

func (a *InfraAnalyzer) Name() string { return "infra" }
func (a *InfraAnalyzer) Languages() []string { return []string{} }
func (a *InfraAnalyzer) CanAnalyze(path string) bool {
	base := filepath.Base(path)
	if base == "Dockerfile" || base == "Containerfile" {
		return true
	}
	ext := strings.ToLower(filepath.Ext(path))
	return (ext == ".yml" || ext == ".yaml") && (strings.Contains(base, "compose") || strings.Contains(base, "deploy") || strings.Contains(base, "service") || strings.Contains(base, "k8s") || strings.Contains(base, "deployment"))
}

func (a *InfraAnalyzer) Analyze(ctx context.Context, r Reader, files []FileContent) (*Result, error) {
	res := &Result{}
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		a.analyzeFile(f, res)
	}
	return res, nil
}

func (a *InfraAnalyzer) analyzeFile(f FileContent, res *Result) {
	base := filepath.Base(f.Path)

	switch {
	case base == "Dockerfile" || base == "Containerfile":
		a.analyzeDockerfile(f, res)
	case strings.Contains(base, "compose"):
		a.analyzeCompose(f, res)
	default:
		a.analyzeKubernetes(f, res)
	}
}

func (a *InfraAnalyzer) analyzeDockerfile(f FileContent, res *Result) {
	var images []string
	for _, m := range dockerfileRe.FindAllStringSubmatch(string(f.Content), -1) {
		if len(m) >= 2 {
			images = append(images, m[1])
		}
	}
	res.Infra = append(res.Infra, ir.Infrastructure{
		ID: "infra:dockerfile:" + f.Path, Type: "dockerfile", Path: f.Path,
		Summary: map[string]any{"images": images}, Confidence: "high",
		SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
	})
}

func (a *InfraAnalyzer) analyzeCompose(f FileContent, res *Result) {
	var doc struct {
		Services map[string]struct {
			Image string `yaml:"image"`
		} `yaml:"services"`
	}
	if err := yaml.Unmarshal(f.Content, &doc); err != nil {
		res.Unsupported = append(res.Unsupported, ir.Unsupported{Kind: "infrastructure", Note: "compose parse error", Path: f.Path, Reason: "parse_error"})
		return
	}
	services := make([]string, 0, len(doc.Services))
	images := make([]string, 0, len(doc.Services))
	for name, svc := range doc.Services {
		services = append(services, name)
		if svc.Image != "" {
			images = append(images, svc.Image)
		}
	}
	res.Infra = append(res.Infra, ir.Infrastructure{
		ID: "infra:compose:" + f.Path, Type: "compose", Path: f.Path,
		Summary: map[string]any{"services": services, "images": images}, Confidence: "high",
		SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
	})
}

func (a *InfraAnalyzer) analyzeKubernetes(f FileContent, res *Result) {
	var doc struct {
		Kind     string `yaml:"kind"`
		Metadata struct {
			Name string `yaml:"name"`
		} `yaml:"metadata"`
		Spec struct {
			Template struct {
				Spec struct {
					Containers []struct {
						Name  string `yaml:"name"`
						Image string `yaml:"image"`
					} `yaml:"containers"`
				} `yaml:"spec"`
			} `yaml:"template"`
		} `yaml:"spec"`
	}
	if err := yaml.Unmarshal(f.Content, &doc); err != nil {
		res.Unsupported = append(res.Unsupported, ir.Unsupported{Kind: "infrastructure", Note: "k8s parse error", Path: f.Path, Reason: "parse_error"})
		return
	}
	if doc.Kind == "" {
		return
	}
	var images []string
	for _, c := range doc.Spec.Template.Spec.Containers {
		if c.Image != "" {
			images = append(images, c.Image)
		}
	}
	res.Infra = append(res.Infra, ir.Infrastructure{
		ID: "infra:k8s:" + doc.Kind + ":" + doc.Metadata.Name, Type: "k8s-" + strings.ToLower(doc.Kind), Path: f.Path,
		Summary: map[string]any{"name": doc.Metadata.Name, "images": images}, Confidence: "medium",
		SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "medium", Method: "discovered"}},
	})
}
