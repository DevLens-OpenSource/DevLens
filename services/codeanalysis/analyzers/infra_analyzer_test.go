package analyzers

import (
	"context"
	"testing"
)

func TestDockerfileAnalyzer(t *testing.T) {
	src := `FROM golang:1.23
WORKDIR /app
COPY . .
RUN go build -o /app/bin .
`
	a := &InfraAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "Dockerfile", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Infra) != 1 {
		t.Fatalf("expected 1 infra resource, got %d", len(res.Infra))
	}
	if res.Infra[0].Type != "dockerfile" {
		t.Errorf("expected dockerfile, got %s", res.Infra[0].Type)
	}
}

func TestComposeAnalyzer(t *testing.T) {
	yaml := `services:
  api:
    image: my-app:latest
  db:
    image: postgres:16
`
	a := &InfraAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "docker-compose.yml", Content: []byte(yaml),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Infra) != 1 {
		t.Fatalf("expected 1 infra resource, got %d", len(res.Infra))
	}
	if res.Infra[0].Type != "compose" {
		t.Errorf("expected compose, got %s", res.Infra[0].Type)
	}
	services, ok := res.Infra[0].Summary["services"].([]string)
	if !ok || len(services) != 2 {
		t.Errorf("expected 2 services, got %v", res.Infra[0].Summary["services"])
	}
}

func TestKubernetesAnalyzer(t *testing.T) {
	yaml := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: orders
spec:
  template:
    spec:
      containers:
        - name: orders
          image: orders:1.0.0
`
	a := &InfraAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "k8s/deployment.yaml", Content: []byte(yaml),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Infra) != 1 {
		t.Fatalf("expected 1 infra resource, got %d", len(res.Infra))
	}
	if res.Infra[0].Type != "k8s-deployment" {
		t.Errorf("expected k8s-deployment, got %s", res.Infra[0].Type)
	}
}
