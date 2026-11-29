// Package ir defines the versioned DevLens Intermediate Representation (IR)
// shared by every service. See docs/architecture/05-devlens-ir-schema.md.
package ir

// SchemaVersion is the current IR schema version (additive minor bump for
// InfraWise resource data; v1.0.0 remains valid input for consumers).
const SchemaVersion = "1.1.0"

// MinSchemaVersion is the oldest schema version this IR supports reading.
const MinSchemaVersion = "1.0.0"

// SupportsVersion reports whether an incoming schema version is within the
// range this IR can safely process. Strict equality is intentionally avoided
// so additive minor bumps do not break existing consumers; anything outside
// the supported range is rejected loudly.
func SupportsVersion(v string) bool {
	if v == SchemaVersion || v == MinSchemaVersion {
		return true
	}
	return false
}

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
	InfraResources []InfraResource `json:"infraResources,omitempty"`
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
	// Version holds the detected dependency version when known (additive for
	// ShipCheck dependency intelligence; optional and empty otherwise).
	Version      string     `json:"version,omitempty"`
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

// InfraResource is a rich, evidence-backed infrastructure resource detected by
// InfraWise. It is additive to the IR: RepoMap consumers that only understand
// v1.0.0 can ignore this field entirely.
type InfraResource struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"` // dockerfile|container|compose|k8s|helm|terraform|cft|pulumi|cloud|external
	Subtype   string `json:"subtype,omitempty"` // e.g. Deployment, Service, Ingress, EC2, S3, rds
	Name      string `json:"name,omitempty"`
	Provider  string `json:"provider,omitempty"` // aws|azure|gcp|self-hosted|none
	Region    string `json:"region,omitempty"`
	Namespace string `json:"namespace,omitempty"`

	// Config captures declared resource configuration. Environment variable
	// references are stored as names only, never values (secrets excluded).
	Config InfraConfig `json:"config"`

	// Relationships link this resource to other resources/components.
	Relationships []ResourceRelationship `json:"relationships,omitempty"`

	// PricingHint is a normalized resource type used to select a cost line item.
	PricingHint string `json:"pricingHint,omitempty"`

	SourceEvidence []Evidence `json:"sourceEvidence,omitempty"`
	Confidence    string     `json:"confidence"` // high|medium|low
	UnsupportedNote string   `json:"unsupportedNote,omitempty"`
}

// InfraConfig holds declared resource configuration fields.
type InfraConfig struct {
	Image       string          `json:"image,omitempty"`
	Replicas   *int           `json:"replicas,omitempty"`
	CPU        string          `json:"cpu,omitempty"`
	Memory     string          `json:"memory,omitempty"`
	Storage    string          `json:"storage,omitempty"`
	Ports      []string        `json:"ports,omitempty"`
	Volumes    []string        `json:"volumes,omitempty"`
	Networks   []string        `json:"networks,omitempty"`
	EnvRefs    []string        `json:"envRefs,omitempty"` // names only
	Limits     *ResourceLimits `json:"limits,omitempty"`
	ClassName   string          `json:"storageClassName,omitempty"`
	ServiceType string          `json:"serviceType,omitempty"`
}

// ResourceLimits captures declared container resource requests/limits.
type ResourceLimits struct {
	RequestCPU    string `json:"requestCpu,omitempty"`
	RequestMemory string `json:"requestMemory,omitempty"`
	LimitCPU      string `json:"limitCpu,omitempty"`
	LimitMemory   string `json:"limitMemory,omitempty"`
}

// ResourceRelationship is a directed relationship between two resources.
type ResourceRelationship struct {
	Kind string `json:"kind"` // depends-on|exposes|uses-volume|uses-network|deploys-to|references-secret|managed-by
	To   string `json:"to"`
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
