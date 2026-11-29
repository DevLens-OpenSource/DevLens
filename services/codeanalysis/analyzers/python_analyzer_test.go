package analyzers

import (
	"context"
	"testing"
)

func TestPythonFlaskRoutes(t *testing.T) {
	src := `from flask import Flask

app = Flask(__name__)

@app.route("/api/orders")
def list_orders():
    return "[]"

@app.route("/api/orders", methods=["POST"])
def create_order():
    return "{}"
`
	a := &PythonAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "app.py", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}

	if len(res.Dependencies) != 1 {
		t.Errorf("expected 1 import dep, got %d", len(res.Dependencies))
	}
	if len(res.APIEndpoints) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(res.APIEndpoints))
	}
	if res.APIEndpoints[0].Method != "GET" || res.APIEndpoints[0].Path != "/api/orders" {
		t.Errorf("unexpected first endpoint: %s %s", res.APIEndpoints[0].Method, res.APIEndpoints[0].Path)
	}
	if res.APIEndpoints[1].Method != "POST" {
		t.Errorf("expected POST, got %s", res.APIEndpoints[1].Method)
	}
}

func TestPythonFastAPI(t *testing.T) {
	src := `from fastapi import FastAPI

app = FastAPI()

@app.get("/health")
def health():
    return {"ok": True}
`
	a := &PythonAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "main.py", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.APIEndpoints) != 1 {
		t.Fatalf("expected 1 endpoint, got %d", len(res.APIEndpoints))
	}
	if res.APIEndpoints[0].Method != "GET" {
		t.Errorf("expected GET, got %s", res.APIEndpoints[0].Method)
	}
}
