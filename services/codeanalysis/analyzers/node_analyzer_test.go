package analyzers

import (
	"context"
	"testing"
)

func TestNodeAnalyzerExpressRoutes(t *testing.T) {
	src := `const express = require("express");
const app = express();

app.get("/api/orders", (req, res) => {
  res.json([]);
});

app.post("/api/orders", (req, res) => {
  res.json({});
});
`
	a := &NodeAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "server.js", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.APIEndpoints) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(res.APIEndpoints))
	}
	if res.APIEndpoints[0].Method != "GET" || res.APIEndpoints[0].Path != "/api/orders" {
		t.Errorf("unexpected first endpoint: %s %s", res.APIEndpoints[0].Method, res.APIEndpoints[0].Path)
	}
}

func TestNodeAnalyzerPackageJSON(t *testing.T) {
	pkg := `{
  "name": "my-app",
  "dependencies": {
    "express": "^4.18.0",
    "mongoose": "^8.0.0"
  }
}
`
	a := &NodeAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "package.json", Content: []byte(pkg),
	}})
	if err != nil {
		t.Fatal(err)
	}

	foundPkg := false
	for _, c := range res.Components {
		if c.Type == "package" && c.Name == "my-app" {
			foundPkg = true
		}
	}
	if !foundPkg {
		t.Error("expected package component my-app")
	}

	if len(res.Dependencies) != 2 {
		t.Errorf("expected 2 dependencies, got %d", len(res.Dependencies))
	}
}
