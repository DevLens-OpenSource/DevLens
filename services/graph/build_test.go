package main

import (
	"testing"

	"github.com/devlens/shared/ir"
)

func TestBuildGraphBasics(t *testing.T) {
	env := ir.NewEnvelope("ir-1", ir.Source{Type: "github", Location: "https://github.com/o/r"})
	env.Repository.Name = "r"
	env.Components = []ir.Component{
		{ID: "comp:svc:a", Type: "service", Name: "a", Language: "Go", Path: "svc/a"},
		{ID: "comp:svc:b", Type: "service", Name: "b", Language: "Go", Path: "svc/b"},
	}
	env.Dependencies = []ir.Dependency{
		{ID: "dep:1", Kind: "service-call", From: "comp:svc:a", To: "comp:svc:b"},
	}

	g := BuildGraph(env, "graph-1")

	if len(g.Nodes) != 3 {
		t.Errorf("expected 3 nodes, got %d", len(g.Nodes))
	}
	if len(g.Edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(g.Edges))
	}
	if g.Edges[0].Source != "comp:svc:a" || g.Edges[0].Target != "comp:svc:b" {
		t.Errorf("unexpected edge direction: %v", g.Edges[0])
	}
}

func TestBuildGraphIgnoresOrphanDeps(t *testing.T) {
	env := ir.NewEnvelope("ir-1", ir.Source{Type: "github", Location: "https://github.com/o/r"})
	env.Repository.Name = "r"
	env.Components = []ir.Component{
		{ID: "comp:svc:a", Type: "service", Name: "a", Language: "Go"},
	}
	// dep references a missing component c; should be skipped.
	env.Dependencies = []ir.Dependency{
		{ID: "dep:1", Kind: "service-call", From: "comp:svc:a", To: "comp:svc:c"},
	}

	g := BuildGraph(env, "graph-1")
	if len(g.Edges) != 0 {
		t.Errorf("expected no edges for orphan dep, got %d", len(g.Edges))
	}
}

func TestGraphAddNodeDedup(t *testing.T) {
	g := NewGraph("graph-1")
	g.AddNode(GraphNode{ID: "n1", Type: "service", Label: "a"})
	g.AddNode(GraphNode{ID: "n1", Type: "service", Label: "a"})
	if len(g.Nodes) != 1 {
		t.Errorf("expected dedup to 1 node, got %d", len(g.Nodes))
	}
}

func TestGraphFilter(t *testing.T) {
	g := NewGraph("graph-1")
	g.AddNode(GraphNode{ID: "n1", Type: "service", Label: "orders", Meta: map[string]string{"language": "Go"}})
	g.AddNode(GraphNode{ID: "n2", Type: "service", Label: "payments", Meta: map[string]string{"language": "Java"}})

	got := g.FilterNodes("service", "Go", "")
	if len(got) != 1 || got[0].ID != "n1" {
		t.Errorf("filter by language failed: %v", got)
	}

	got = g.FilterNodes("", "", "pay")
	if len(got) != 1 || got[0].ID != "n2" {
		t.Errorf("filter by query failed: %v", got)
	}
}
