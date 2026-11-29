package analyzers

import (
	"context"
	"testing"

	"github.com/devlens/shared/ir"
)

func TestDeepAnalyzerDockerfile(t *testing.T) {
	src := `FROM golang:1.23
EXPOSE 8080
ENV APP_PORT=8080
ARG BUILD_ENV
VOLUME ["/data"]
`
	a := &DeepInfraAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "Dockerfile", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.InfraResources) != 1 {
		t.Fatalf("expected 1 InfraResource, got %d", len(res.InfraResources))
	}
	r := res.InfraResources[0]
	if r.Kind != "dockerfile" || r.Config.Image != "golang:1.23" {
		t.Errorf("unexpected resource: %+v", r)
	}
	if len(r.Config.Ports) != 1 || r.Config.Ports[0] != "8080" {
		t.Errorf("ports not parsed: %+v", r.Config.Ports)
	}
	if len(r.Config.EnvRefs) != 2 {
		t.Errorf("env refs not parsed: %+v", r.Config.EnvRefs)
	}
	if len(r.Config.Volumes) != 1 || r.Config.Volumes[0] != "/data" {
		t.Errorf("volumes not parsed: %+v", r.Config.Volumes)
	}
}

func TestDeepAnalyzerCompose(t *testing.T) {
	src := `services:
  web:
    image: nginx:1.25
    ports:
      - "8080:80"
    environment:
      - DATABASE_URL=postgres://x
    volumes:
      - data:/var/lib/data
    networks:
      - front
    depends_on:
      - db
  db:
    image: postgres:16
volumes:
  data:
networks:
  front:
`
	a := &DeepInfraAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "docker-compose.yml", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.InfraResources) < 3 {
		t.Fatalf("expected at least 3 resources (web, db, volume), got %d", len(res.InfraResources))
	}

	var web *ir.InfraResource
	for i := range res.InfraResources {
		if res.InfraResources[i].Name == "web" {
			web = &res.InfraResources[i]
			break
		}
	}
	if web == nil {
		t.Fatal("web service not found")
	}
	if len(web.Config.Ports) != 1 || web.Config.Ports[0] != "80" {
		t.Errorf("container port not extracted: %+v", web.Config.Ports)
	}
	if len(web.Config.EnvRefs) != 1 || web.Config.EnvRefs[0] != "DATABASE_URL" {
		t.Errorf("env refs not names-only: %+v", web.Config.EnvRefs)
	}
	if len(web.Config.Networks) != 1 || web.Config.Networks[0] != "front" {
		t.Errorf("networks not parsed: %+v", web.Config.Networks)
	}
	if len(web.Relationships) != 1 || web.Relationships[0].To != "db" {
		t.Errorf("depends_on not parsed: %+v", web.Relationships)
	}
}

func TestDeepAnalyzerKubernetes(t *testing.T) {
	src := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: orders
  namespace: prod
spec:
  replicas: 3
  template:
    spec:
      containers:
        - name: orders
          image: orders:1.0.0
          ports:
            - containerPort: 8080
          env:
            - name: DATABASE_URL
          resources:
            requests:
              cpu: 250m
              memory: 512Mi
            limits:
              cpu: "1"
              memory: 1Gi
      volumes:
        - name: data
          persistentVolumeClaim:
            claimName: orders-pvc
`
	a := &DeepInfraAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "k8s/deployment.yaml", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.InfraResources) != 1 {
		t.Fatalf("expected 1 resource, got %d", len(res.InfraResources))
	}
	r := res.InfraResources[0]
	if r.Kind != "k8s" || r.Subtype != "Deployment" || r.Name != "orders" || r.Namespace != "prod" {
		t.Errorf("unexpected k8s resource: %+v", r)
	}
	if r.Config.Replicas == nil || *r.Config.Replicas != 3 {
		t.Errorf("replicas not parsed: %+v", r.Config.Replicas)
	}
	if r.Config.Image != "orders:1.0.0" {
		t.Errorf("image not parsed: %q", r.Config.Image)
	}
	if len(r.Config.EnvRefs) != 1 || r.Config.EnvRefs[0] != "DATABASE_URL" {
		t.Errorf("env refs not parsed: %+v", r.Config.EnvRefs)
	}
	if r.Config.Limits == nil || r.Config.Limits.RequestCPU != "250m" || r.Config.Limits.LimitMemory != "1Gi" {
		t.Errorf("limits not parsed: %+v", r.Config.Limits)
	}
	if len(r.Relationships) != 1 || r.Relationships[0].To != "persistentvolumeclaim:orders-pvc" {
		t.Errorf("pvc relationship not parsed: %+v", r.Relationships)
	}
}

type resourceRef = ir.InfraResource

func TestDeepAnalyzerHelmAndTerraform(t *testing.T) {
	a := &DeepInfraAnalyzer{}

	helm := `apiVersion: v2
name: mychart
version: 0.1.0
appVersion: "1.16.0"
`
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "chart/Chart.yaml", Content: []byte(helm),
	}})
	if err != nil {
		t.Fatal(err)
	}
	foundChart := false
	for _, r := range res.InfraResources {
		if r.Kind == "helm" && r.Subtype == "chart" && r.Name == "mychart" {
			foundChart = true
		}
	}
	if !foundChart {
		t.Error("helm chart not detected")
	}

	tf := `provider "aws" {
  region = "us-east-1"
}
resource "aws_instance" "web" {
  ami = "ami-123"
}
`
	res2, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "infra/main.tf", Content: []byte(tf),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.InfraResources) != 2 {
		t.Fatalf("expected 2 terraform resources, got %d", len(res2.InfraResources))
	}
	var sawProvider, sawInstance bool
	for _, r := range res2.InfraResources {
		if r.Subtype == "provider" && r.Provider == "aws" {
			sawProvider = true
		}
		if r.Subtype == "aws_instance" {
			sawInstance = true
		}
	}
	if !sawProvider {
		t.Error("terraform provider not parsed")
	}
	if !sawInstance {
		t.Error("terraform resource type not parsed")
	}
}
