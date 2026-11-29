package analyzers

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/devlens/shared/ir"
)

// DeepInfraAnalyzer discovers rich, evidence-backed infrastructure resources
// (InfraResource) from Docker, Compose, Kubernetes, Helm, and Terraform files.
// It is additive to the shallow InfraAnalyzer and never invents resources.
type DeepInfraAnalyzer struct{}

func init() { Register(&DeepInfraAnalyzer{}) }

func (a *DeepInfraAnalyzer) Name() string { return "infra-deep" }
func (a *DeepInfraAnalyzer) Languages() []string { return []string{} }

var (
	dockerfileFromRe = regexp.MustCompile(`(?m)^FROM\s+(\S+)`)
	dockerfileExposeRe = regexp.MustCompile(`(?m)^EXPOSE\s+(.+)$`)
	dockerfileEnvRe = regexp.MustCompile(`(?m)^ENV\s+(\S+)`)
	dockerfileVolumeRe = regexp.MustCompile(`(?m)^VOLUME\s+\[?["']?([^"'\]]+)["']?\]?`)
	containerfileNameRe = regexp.MustCompile(`(?m)^ARG\s+([A-Za-z_][A-Za-z0-9_]*)`)
)

func (a *DeepInfraAnalyzer) CanAnalyze(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	switch {
	case base == "dockerfile" || base == "containerfile":
		return true
	case strings.HasSuffix(base, ".yaml") || strings.HasSuffix(base, ".yml"):
		return strings.Contains(base, "compose") ||
			strings.Contains(base, "k8s") ||
			strings.Contains(path, "chart.yaml") ||
			strings.Contains(path, "values.yaml") ||
			strings.Contains(path, "deployment") ||
			strings.Contains(path, "service") ||
			strings.Contains(path, "ingress") ||
			strings.Contains(path, "statefulset") ||
			strings.Contains(path, "daemonset") ||
			strings.Contains(path, "configmap") ||
			strings.Contains(path, "secret") ||
			strings.Contains(path, "persistentvolume") ||
			strings.Contains(path, "storageclass") ||
			strings.Contains(path, "hpa") ||
			strings.Contains(path, "cronjob") ||
			strings.Contains(path, "namespace") ||
			strings.Contains(path, "helm")
	case strings.HasSuffix(base, ".tf"):
		return true
	}
	return false
}

func (a *DeepInfraAnalyzer) Analyze(ctx context.Context, r Reader, files []FileContent) (*Result, error) {
	res := &Result{}
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		a.analyzeFile(f, res)
	}
	return res, nil
}

func (a *DeepInfraAnalyzer) analyzeFile(f FileContent, res *Result) {
	base := strings.ToLower(filepath.Base(f.Path))
	switch {
	case base == "dockerfile" || base == "containerfile":
		a.analyzeDockerfile(f, res)
	case strings.HasSuffix(base, ".yaml") || strings.HasSuffix(base, ".yml"):
		a.analyzeYAML(f, res)
	case strings.HasSuffix(base, ".tf"):
		a.analyzeTerraform(f, res)
	}
}

// ---------- Dockerfile ----------

func (a *DeepInfraAnalyzer) analyzeDockerfile(f FileContent, res *Result) {
	content := string(f.Content)
	images := dockerfileFromRe.FindAllStringSubmatch(content, -1)

	vis := []string{}
	for _, m := range dockerfileExposeRe.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 {
			for _, p := range strings.Fields(m[1]) {
				vis = append(vis, p)
			}
		}
	}

	envRefs := []string{}
	for _, m := range dockerfileEnvRe.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 {
			name := strings.SplitN(m[1], "=", 2)[0]
			envRefs = append(envRefs, name)
		}
	}
	for _, m := range containerfileNameRe.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 {
			envRefs = append(envRefs, m[1])
		}
	}

	volumes := []string{}
	for _, m := range dockerfileVolumeRe.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 {
			vol := strings.TrimSpace(m[1])
			vol = strings.TrimPrefix(vol, "[")
			vol = strings.TrimSuffix(vol, "]")
			vol = strings.Trim(vol, "\"'")
			volumes = append(volumes, vol)
		}
	}

	header := "Dockerfile"
	if strings.Contains(base(f.Path), "containerfile") {
		header = "Containerfile"
	}

	if len(images) > 0 {
		res.InfraResources = append(res.InfraResources, ir.InfraResource{
			ID: "infra:docker:" + f.Path, Kind: "dockerfile", Name: header,
			Provider: "none",
			Config: ir.InfraConfig{
				Image: images[0][1], Ports: vis, EnvRefs: envRefs, Volumes: volumes,
			},
			SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
			Confidence: "high",
		})
	}
}

func base(p string) string { return filepath.Base(p) }

// ---------- YAML (compose / k8s / helm) ----------

// Generic YAML doc node so we can inspect arbitrary shape.
type yamlDoc struct {
	Root yaml.Node
}

func (a *DeepInfraAnalyzer) analyzeYAML(f FileContent, res *Result) {
	base := strings.ToLower(filepath.Base(f.Path))
	if strings.Contains(base, "compose") || strings.Contains(base, "compose.yml") || strings.Contains(base, "docker-compose") {
		a.analyzeCompose(f, res)
		return
	}
	if strings.Contains(base, "chart.yaml") || strings.Contains(base, "values.yaml") {
		a.analyzeHelm(f, res)
		return
	}
	a.analyzeKubernetes(f, res)
}

// Compose: parse the overall services map into rich resources.
type composeDoc struct {
	Services map[string]composeService `yaml:"services"`
	Volumes  map[string]any            `yaml:"volumes"`
	Networks map[string]any            `yaml:"networks"`
}

type composeService struct {
	Image       string            `yaml:"image"`
	Build       any              `yaml:"build"`
	Ports       []string          `yaml:"ports"`
	Environment any              `yaml:"environment"`
	Volumes     []string          `yaml:"volumes"`
	Networks    any              `yaml:"networks"`
	DependsOn   any              `yaml:"depends_on"`
	Deploy      map[string]any    `yaml:"deploy"`
	Restart     string            `yaml:"restart"`
}

func (a *DeepInfraAnalyzer) analyzeCompose(f FileContent, res *Result) {
	var doc composeDoc
	if err := yaml.Unmarshal(f.Content, &doc); err != nil {
		res.Unsupported = append(res.Unsupported, ir.Unsupported{Kind: "infrastructure", Note: "compose parse error", Path: f.Path, Reason: "parse_error"})
		return
	}

	for name, svc := range doc.Services {
		envRefs := extractEnvRefs(svc.Environment)
		topology := extractStrings(svc.Networks)
		deps := extractStrings(svc.DependsOn)

		// Ports: normalize "8080:80" -> "80" (container port) or pass through.
		ports := normalizePorts(svc.Ports)

		var limits *ir.ResourceLimits
		if deploy, ok := svc.Deploy["resources"]; ok {
			if m, ok := deploy.(map[string]any); ok {
				if req, ok := m["limits"]; ok {
					if rm, ok := req.(map[string]any); ok {
						limits = &ir.ResourceLimits{
							LimitCPU:    toString(rm["cpus"]),
							LimitMemory: toString(rm["memory"]),
						}
					}
				}
			}
		}

		res.InfraResources = append(res.InfraResources, ir.InfraResource{
			ID: "infra:compose:" + name, Kind: "compose", Subtype: "service", Name: name,
			Provider: "none",
			Config: ir.InfraConfig{
				Image: svc.Image, Ports: ports, Volumes: svc.Volumes,
				Networks: topology, EnvRefs: envRefs, Limits: limits,
			},
			Relationships: depsToRelationships(deps, "depends-on"),
			SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
			Confidence: "high",
		})
	}

	// Volumes/networks declared in compose become their own resources.
	for v := range doc.Volumes {
		res.InfraResources = append(res.InfraResources, ir.InfraResource{
			ID: "infra:compose:volume:" + v, Kind: "compose", Subtype: "volume", Name: v,
			Provider: "none",
			SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
			Confidence: "high",
		})
	}
	for n := range doc.Networks {
		res.InfraResources = append(res.InfraResources, ir.InfraResource{
			ID: "infra:compose:network:" + n, Kind: "compose", Subtype: "network", Name: n,
			Provider: "none",
			SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
			Confidence: "high",
		})
	}
}

// ---------- Kubernetes ----------

// k8sDoc captures the common manifest envelope.
type k8sDoc struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name        string `yaml:"name"`
		Namespace   string `yaml:"namespace"`
		Labels      map[string]string `yaml:"labels"`
	} `yaml:"metadata"`
	Spec yaml.Node `yaml:"spec"`
}

func (a *DeepInfraAnalyzer) analyzeKubernetes(f FileContent, res *Result) {
	// Decode the envelope; detect multi-doc manifests (---).
	dec := yaml.NewDecoder(strings.NewReader(string(f.Content)))
	for {
		var doc k8sDoc
		err := dec.Decode(&doc)
		if err != nil {
			break
		}
		if doc.Kind == "" {
			continue
		}
		a.analyzeK8sDoc(f, doc, res)
	}
}

func (a *DeepInfraAnalyzer) analyzeK8sDoc(f FileContent, doc k8sDoc, res *Result) {
	kind := strings.ToLower(doc.Kind)

	// Extract container info for workload kinds.
	containers := []struct {
		Name    string
		Image   string
		Ports   []string
		EnvRefs []string
		Limits  *ir.ResourceLimits
	}{}

	switch kind {
	case "deployment", "statefulset", "daemonset", "job", "cronjob", "replicaset":
		containers = extractContainers(doc.Spec)
	case "pod":
		containers = extractContainers(doc.Spec)
	}

	var cfg ir.InfraConfig
	if len(containers) > 0 {
		cfg.Image = containers[0].Image
		cfg.Ports = containers[0].Ports
		cfg.EnvRefs = containers[0].EnvRefs
		cfg.Limits = containers[0].Limits
	}

	// Replicas for scalable kinds.
	if replicas, ok := scalarInt(doc.Spec, "replicas"); ok {
		cfg.Replicas = &replicas
	}
	// Storage class (PVC / storageclass).
	if sc, ok := scalarString(doc.Spec, "storageClassName"); ok {
		cfg.ClassName = sc
	}

	// Relationships for workloads: selectors match services; occupy below.
	deps := []ir.ResourceRelationship{}

	// Extract PVC references from volumes (may be nested under template.spec).
	for _, seq := range nodeFindAll(doc.Spec, "volumes") {
		if seq.Kind != yaml.SequenceNode {
			continue
		}
		for _, v := range seq.Content {
			if name := nodeKey(*v, "name"); name != "" {
				if pvc := nodeKeyPath(*v, "persistentVolumeClaim", "claimName"); pvc != "" {
					deps = append(deps, ir.ResourceRelationship{Kind: "uses-volume", To: "persistentvolumeclaim:" + pvc})
				} else {
					deps = append(deps, ir.ResourceRelationship{Kind: "uses-volume", To: "volume:" + name})
				}
			}
		}
	}

	res.InfraResources = append(res.InfraResources, ir.InfraResource{
		ID: "infra:k8s:" + kind + ":" + doc.Metadata.Name, Kind: "k8s", Subtype: doc.Kind,
		Name: doc.Metadata.Name, Provider: "none", Namespace: doc.Metadata.Namespace,
		Config: cfg,
		Relationships: deps,
		SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "medium", Method: "discovered"}},
		Confidence: "medium",
	})
}

// ---------- Helm ----------

func (a *DeepInfraAnalyzer) analyzeHelm(f FileContent, res *Result) {
	base := strings.ToLower(filepath.Base(f.Path))
	if strings.Contains(base, "chart.yaml") {
		var chart struct {
			Name    string `yaml:"name"`
			Version string `yaml:"version"`
			AppVersion string `yaml:"appVersion"`
		}
		if err := yaml.Unmarshal(f.Content, &chart); err == nil {
			res.InfraResources = append(res.InfraResources, ir.InfraResource{
				ID: "infra:helm:chart:" + chart.Name, Kind: "helm", Subtype: "chart", Name: chart.Name,
				Provider: "none",
				Config: ir.InfraConfig{ClassName: chart.Version},
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "high", Method: "discovered"}},
				Confidence: "high",
			})
		}
	}
}

// ---------- Terraform ----------

var tfResourceRe = regexp.MustCompile(`(?m)^resource\s+"([^"]+)"\s+"([^"]+)"\s*{`)
var tfProviderRe = regexp.MustCompile(`(?m)^provider\s+"([^"]+)"`)

func (a *DeepInfraAnalyzer) analyzeTerraform(f FileContent, res *Result) {
	content := string(f.Content)
	for _, m := range tfResourceRe.FindAllStringSubmatch(content, -1) {
		if len(m) >= 3 {
			res.InfraResources = append(res.InfraResources, ir.InfraResource{
				ID: "infra:terraform:" + m[1] + ":" + m[2], Kind: "terraform", Subtype: m[1], Name: m[2],
				Provider: "none",
				PricingHint: m[1],
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "medium", Method: "discovered"}},
				Confidence: "medium",
			})
		}
	}
	for _, m := range tfProviderRe.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 {
			res.InfraResources = append(res.InfraResources, ir.InfraResource{
				ID: "infra:terraform:provider:" + m[1], Kind: "terraform", Subtype: "provider", Name: m[1],
				Provider: m[1],
				SourceEvidence: []ir.Evidence{{File: f.Path, LineStart: 1, LineEnd: 1, Confidence: "medium", Method: "discovered"}},
				Confidence: "medium",
			})
		}
	}
}

// ---------- helpers ----------

func extractEnvRefs(v any) []string {
	var out []string
	switch val := v.(type) {
	case map[string]any:
		for k := range val {
			out = append(out, k)
		}
	case []any:
		for _, item := range val {
			if s, ok := item.(string); ok {
				parts := strings.SplitN(s, "=", 2)
				out = append(out, parts[0])
			}
		}
	}
	return out
}

func extractStrings(v any) []string {
	var out []string
	switch val := v.(type) {
	case []string:
		out = append(out, val...)
	case []any:
		for _, item := range val {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
	case map[string]any:
		for k := range val {
			out = append(out, k)
		}
	}
	return out
}

func normalizePorts(ports []string) []string {
	var out []string
	for _, p := range ports {
		if i := strings.Index(p, ":"); i >= 0 {
			out = append(out, p[i+1:])
		} else {
			out = append(out, p)
		}
	}
	return out
}

func depsToRelationships(deps []string, kind string) []ir.ResourceRelationship {
	var out []ir.ResourceRelationship
	for _, d := range deps {
		out = append(out, ir.ResourceRelationship{Kind: kind, To: d})
	}
	return out
}

func toString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// k8s container extraction helpers that walk the yaml.Node tree.
func extractContainers(spec yaml.Node) []struct {
	Name    string
	Image   string
	Ports   []string
	EnvRefs []string
	Limits  *ir.ResourceLimits
} {
	var out []struct {
		Name    string
		Image   string
		Ports   []string
		EnvRefs []string
		Limits  *ir.ResourceLimits
	}
	for _, seq := range nodeFindAll(spec, "containers") {
		if seq.Kind != yaml.SequenceNode {
			continue
		}
		for _, c := range seq.Content {
			name := nodeKey(*c, "name")
			image := nodeKey(*c, "image")
			ports := nodeMapKeys(*c, "ports", "containerPort")
			envRefs := nodeEnvRefs(*c)
			limits := nodeLimits(*c)
			out = append(out, struct {
				Name    string
				Image   string
				Ports   []string
				EnvRefs []string
				Limits  *ir.ResourceLimits
			}{name, image, ports, envRefs, limits})
		}
	}
	return out
}

// nodeFindAll returns all mapping nodes under key across the tree.
func nodeFindAll(root yaml.Node, key string) []yaml.Node {
	var out []yaml.Node
	var walk func(n *yaml.Node)
	walk = func(n *yaml.Node) {
		if n == nil {
			return
		}
		if n.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(n.Content); i += 2 {
				if n.Content[i].Value == key {
					out = append(out, *n.Content[i+1])
				}
				walk(n.Content[i])
				walk(n.Content[i+1])
			}
		} else if n.Kind == yaml.SequenceNode {
			for _, c := range n.Content {
				walk(c)
			}
		}
	}
	walk(&root)
	return out
}

func nodeKey(node yaml.Node, key string) string {
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			if node.Content[i].Value == key {
				return node.Content[i+1].Value
			}
		}
	}
	return ""
}

func nodeKeyPath(node yaml.Node, keys ...string) string {
	cur := node
	for _, k := range keys {
		v := nodeKey(cur, k)
		if v == "" {
			// try find sub-mapping
			if cur.Kind == yaml.MappingNode {
				for i := 0; i+1 < len(cur.Content); i += 2 {
					if cur.Content[i].Value == k {
						cur = *cur.Content[i+1]
						break
					}
				}
			}
		} else {
			return v
		}
	}
	return ""
}

func nodeMapKeys(node yaml.Node, listKey, valKey string) []string {
	var out []string
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			if node.Content[i].Value == listKey {
				seq := node.Content[i+1]
				if seq.Kind == yaml.SequenceNode {
					for _, item := range seq.Content {
						if v := nodeKey(*item, valKey); v != "" {
							out = append(out, v)
						}
					}
				}
			}
		}
	}
	return out
}

func nodeEnvRefs(node yaml.Node) []string {
	var out []string
	// env list: [{name: X, value: ...}, ...]
	for _, env := range nodeFindAll(node, "env") {
		if env.Kind == yaml.SequenceNode {
			for _, item := range env.Content {
				if name := nodeKey(*item, "name"); name != "" {
					out = append(out, name)
				}
			}
		}
	}
	return out
}

func nodeLimits(node yaml.Node) *ir.ResourceLimits {
	for _, res := range nodeFindAll(node, "resources") {
		if res.Kind != yaml.MappingNode {
			continue
		}
		rl := &ir.ResourceLimits{}
		for i := 0; i+1 < len(res.Content); i += 2 {
			key := res.Content[i].Value
			val := res.Content[i+1]
			if val.Kind != yaml.MappingNode {
				continue
			}
			cpu, mem := "", ""
			for j := 0; j+1 < len(val.Content); j += 2 {
				switch val.Content[j].Value {
				case "cpu":
					cpu = val.Content[j+1].Value
				case "memory":
					mem = val.Content[j+1].Value
				}
			}
			switch key {
			case "limits":
				rl.LimitCPU, rl.LimitMemory = cpu, mem
			case "requests":
				rl.RequestCPU, rl.RequestMemory = cpu, mem
			}
		}
		return rl
	}
	return nil
}

func scalarInt(node yaml.Node, key string) (int, bool) {
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			if node.Content[i].Value == key {
				var n int
				if err := node.Content[i+1].Decode(&n); err == nil {
					return n, true
				}
			}
		}
	}
	return 0, false
}

func scalarString(node yaml.Node, key string) (string, bool) {
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			if node.Content[i].Value == key {
				return node.Content[i+1].Value, true
			}
		}
	}
	return "", false
}

func mapChildren(node yaml.Node, key string) ([]*yaml.Node, bool) {
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			if node.Content[i].Value == key {
				seq := node.Content[i+1]
				if seq.Kind == yaml.SequenceNode {
					return seq.Content, true
				}
			}
		}
	}
	return nil, false
}
