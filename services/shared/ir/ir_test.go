package ir

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSchemaVersionUpdated(t *testing.T) {
	if SchemaVersion != "1.1.0" {
		t.Fatalf("expected SchemaVersion 1.1.0, got %s", SchemaVersion)
	}
}

func TestSupportsVersion(t *testing.T) {
	cases := []struct {
		v   string
		want bool
	}{
		{"1.0.0", true},
		{"1.1.0", true},
		{"1.2.0", false},
		{"2.0.0", false},
		{"", false},
	}
	for _, c := range cases {
		if got := SupportsVersion(c.v); got != c.want {
			t.Errorf("SupportsVersion(%q) = %v, want %v", c.v, got, c.want)
		}
	}
}

func TestEnvelopeRoundTripPreservesLegacyFields(t *testing.T) {
	env := NewEnvelope("ir-1", Source{Type: "github", Location: "https://github.com/owner/repo"})
	env.Repository = Repository{Name: "repo", FilesTotal: 10, BytesTotal: 100}
	env.Components = []Component{{ID: "c1", Name: "app", Type: "module", Confidence: "high"}}
	env.Dependencies = []Dependency{{ID: "d1", From: "c1", To: "c2", Kind: "import", Confidence: "high"}}

	b, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}

	var decoded Envelope
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.SchemaVersion != "1.1.0" {
		t.Errorf("schema version lost: got %s", decoded.SchemaVersion)
	}
	if len(decoded.Components) != 1 || decoded.Components[0].ID != "c1" {
		t.Errorf("components not preserved: %+v", decoded.Components)
	}
	if len(decoded.Dependencies) != 1 {
		t.Errorf("dependencies not preserved: %+v", decoded.Dependencies)
	}
}

func TestInfraResourcesAdditiveAndOmitEmpty(t *testing.T) {
	// A v1.0.0-style envelope (no InfraResources) must still marshal without
	// the new field and unmarshal cleanly.
	env := NewEnvelope("ir-legacy", Source{Type: "local", Location: "/repo"})
	b, _ := json.Marshal(env)
	if strings.Contains(string(b), "infraResources") {
		t.Errorf("empty InfraResources should be omitted: %s", b)
	}

	// An envelope with InfraResources round-trips.
	replicas := 2
	env.InfraResources = []InfraResource{
		{
			ID: "k8s:Deployment:app", Kind: "k8s", Subtype: "Deployment", Name: "app",
			Provider: "gcp", Namespace: "prod",
			Config: InfraConfig{
				Image: "gcr.io/acme/app:1", Replicas: &replicas,
				CPU: "250m", Memory: "512Mi",
				Ports: []string{"8080"}, EnvRefs: []string{"DATABASE_URL"},
			},
			Relationships: []ResourceRelationship{{Kind: "uses-volume", To: "pvc-app"}},
			SourceEvidence: []Evidence{{File: "k8s/deploy.yaml", LineStart: 1, LineEnd: 20, Confidence: "high", Method: "discovered"}},
			Confidence: "high",
		},
	}
	b2, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b2), "infraResources") {
		t.Errorf("InfraResources missing from JSON: %s", b2)
	}

	var decoded Envelope
	if err := json.Unmarshal(b2, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.InfraResources) != 1 {
		t.Fatalf("expected 1 InfraResource, got %d", len(decoded.InfraResources))
	}
	r := decoded.InfraResources[0]
	if r.ID != "k8s:Deployment:app" || r.Config.Image != "gcr.io/acme/app:1" {
		t.Errorf("InfraResource fields not preserved: %+v", r)
	}
	if r.Config.Replicas == nil || *r.Config.Replicas != 2 {
		t.Errorf("replicas not preserved: %+v", r.Config.Replicas)
	}
	if len(r.Config.EnvRefs) != 1 || r.Config.EnvRefs[0] != "DATABASE_URL" {
		t.Errorf("envRefs not preserved: %+v", r.Config.EnvRefs)
	}
	if len(r.Relationships) != 1 || r.Relationships[0].Kind != "uses-volume" {
		t.Errorf("relationships not preserved: %+v", r.Relationships)
	}
}
