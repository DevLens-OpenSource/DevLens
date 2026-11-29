// Package ir defines the versioned DevLens Intermediate Representation (IR)
// shared by every service. See docs/architecture/05-devlens-ir-schema.md.
package ir

// SchemaVersion is the current IR schema version.
const SchemaVersion = "1.0.0"

// Envelope wraps an IR payload and its schema version.
type Envelope struct {
	SchemaVersion string `json:"schemaVersion"`
	IRID          string `json:"irId"`
	Source        Source `json:"source"`
	GeneratedAt   string `json:"generatedAt"`
	Repository    Repository `json:"repository"`
	Components    []Component `json:"components,omitempty"`
	Dependencies  []Dependency `json:"dependencies,omitempty"`
	APIEndpoints  []APIEndpoint `json:"apiEndpoints,omitempty"`
	Databases     []DatabaseIntegration `json:"databaseIntegrations,omitempty"`
	Messaging     []MessagingIntegration `json:"messagingIntegrations,omitempty"`
	Infra         []Infrastructure `json:"infrastructure,omitempty"`
	Relationships []Relationship `json:"relationships,omitempty"`
	Unsupported   []Unsupported `json:"unsupported,omitempty"`
}

// Source identifies where the repository came from.
type Source struct {
	Type     string `json:"type"` // "github" | "local" | "git"
	Location string `json:"location"`
	Commit   string `json:"commit,omitempty"`
}

// Repository is high-level metadata about the analysed repo.
type Repository struct {
	Name        string      `json:"name"`
	URL         string      `json:"url,omitempty"`
	Branch      string      `json:"defaultBranch,omitempty"`
	Commit      string      `json:"commit,omitempty"`
	FilesTotal  int         `json:"filesTotal"`
	DirsTotal   int         `json:"dirsTotal"`
	BytesTotal  int64       `json:"bytesTotal"`
	SizeState   string      `json:"sizeState"` // "ok" | "paused_limits" | "truncated"
	Languages   []Language  `json:"languages,omitempty"`
	Frameworks []Framework `json:"frameworks,omitempty"`
}

type Language struct {
	Name       string  `json:"name"`
	Percentage float64 `json:"percentage"`
}

type Framework struct {
	Name string `json:"name"`
	Confidence string `json:"confidence"` // high|medium|low
}

// FileNode is a tree entry.
type FileNode struct {
	Path     string `json:"path"`
	Type     string `json:"type"` // file|dir
	SizeBytes int64 `json:"sizeBytes"`
	Language string `json:"language,omitempty"`
	Symlink  bool   `json:"symlink"`
	Ignored  bool   `json:"ignored"`
}

// Evidence ties a claim to source lines.
type Evidence struct {
	File      string `json:"file"`
	LineStart int    `json:"lineStart"`
	LineEnd   int    `json:"lineEnd"`
	Confidence string `json:"confidence"` // high|medium|low
	Method    string `json:"method"` // discovered|inferred|heuristic
}

// Component is a detectable unit: service, module, package, etc.
type Component struct {
	ID           string     `json:"id"`
	Type         string     `json:"type"` // service|module|package|library|deployment-unit|controller|entity
	Name         string     `json:"name"`
	Language     string     `json:"language,omitempty"`
	Framework    string     `json:"framework,omitempty"`
	Path         string     `json:"path,omitempty"`
	Meta         map[string]string `json:"meta,omitempty"`
	SourceEvidence []Evidence `json:"sourceEvidence,omitempty"`
	ChildIDs     []string   `json:"childIds,omitempty"`
	Confidence   string     `json:"confidence"`
}

// Dependency is a directed edge between components.
type Dependency struct {
	ID           string     `json:"id"`
	Kind         string     `json:"kind"` // import|package|module|service-call|http-client|container-ref|deploys-to|uses-db|publishes|subscribes|api-route
	From         string     `json:"from"`
	To           string     `json:"to"`
	Detail       map[string]string `json:"detail,omitempty"`
	SourceEvidence []Evidence `json:"sourceEvidence,omitempty"`
	Confidence   string     `json:"confidence"`
}

// APIEndpoint is a detected HTTP route.
type APIEndpoint struct {
	ID        string `json:"id"`
	ComponentID string `json:"componentId"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	HandlerFile string `json:"handlerFile,omitempty"`
	HandlerLine int `json:"handlerLine,omitempty"`
	Framework string `json:"framework,omitempty"`
	Producer  bool `json:"producer"`
	SourceEvidence []Evidence `json:"sourceEvidence,omitempty"`
	Confidence string `json:"confidence"`
}

// DatabaseIntegration is a detected DB connection or dependency.
type DatabaseIntegration struct {
	ID string `json:"id"`
	ComponentID string `json:"componentId"`
	Type string `json:"type"` // sql|nosql|queue|pubsub
	Provider string `json:"provider"`
	HostHint string `json:"hostHint,omitempty"`
	Detail map[string]string `json:"detail,omitempty"`
	SourceEvidence []Evidence `json:"sourceEvidence,omitempty"`
	Confidence string `json:"confidence"`
}

// MessagingIntegration is a detected event/messaging dependency.
type MessagingIntegration struct {
	ID string `json:"id"`
	ComponentID string `json:"componentId"`
	Provider string `json:"provider"`
	Direction string `json:"direction"` // publish|subscribe|both
	Topic string `json:"topic,omitempty"`
	SourceEvidence []Evidence `json:"sourceEvidence,omitempty"`
	Confidence string `json:"confidence"`
}

// Infrastructure is a detected deployment/config resource.
type Infrastructure struct {
	ID string `json:"id"`
	Type string `json:"type"` // dockerfile|compose|k8s-*|helm|terraform|...
	Path string `json:"path"`
	Summary map[string]any `json:"summary,omitempty"`
	SourceEvidence []Evidence `json:"sourceEvidence,omitempty"`
	Confidence string `json:"confidence"`
}

// Relationship is a general relationship between two IR entities.
type Relationship struct {
	ID string `json:"id"`
	Kind string `json:"kind"`
	From string `json:"from"`
	To string `json:"to"`
	Detail map[string]string `json:"detail,omitempty"`
	SourceEvidence []Evidence `json:"sourceEvidence,omitempty"`
	Confidence string `json:"confidence"`
}

// Unsupported records something we could not establish.
type Unsupported struct {
	Kind string `json:"kind"`
	Note string `json:"note"`
	Path string `json:"path,omitempty"`
	Reason string `json:"reason"`
}

// NewEnvelope returns a versioned envelope.
func NewEnvelope(irID string, source Source) *Envelope {
	return &Envelope{
		SchemaVersion: SchemaVersion,
		IRID:          irID,
		Source:        source,
	}
}
