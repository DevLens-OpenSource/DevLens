package main

import (
	"fmt"

	"github.com/devlens/shared/ir"
)

// BuildGraph assembles a Graph from an IR envelope.
// It only uses what is present in the IR; it never invents nodes/edges.
func BuildGraph(env *ir.Envelope, graphID string) *Graph {
	g := NewGraph(graphID)

	// Repository root node.
	rootID := "root:" + env.Repository.Name
	g.AddNode(GraphNode{
		ID:    rootID,
		Type:  "repository",
		Label: env.Repository.Name,
		Meta: map[string]string{
			"language": "",
			"url":      env.Source.Location,
		},
	})

	// Component nodes.
	for _, c := range env.Components {
		g.AddNode(GraphNode{
			ID:    c.ID,
			Type:  c.Type,
			Label: c.Name,
			Meta: map[string]string{
				"language": c.Language,
				"path":    c.Path,
			},
		})
	}

	// Dependency edges. Only add edges whose endpoints exist as nodes
	// (components or root); skip orphans rather than fabricate targets.
	for _, d := range env.Dependencies {
		if g.FindNode(d.From) == nil || g.FindNode(d.To) == nil {
			continue
		}
		g.AddEdge(GraphEdge{
			ID:     d.ID,
			Source: d.From,
			Target: d.To,
			Kind:   d.Kind,
			Label:  d.Kind,
			Detail: d.Detail,
		})
	}

	// API endpoints: attach as nodes linked to their owning component,
	// and link the component to a synthetic "API" boundary node.
	if len(env.APIEndpoints) > 0 {
		apiID := rootID + ":api"
		g.AddNode(GraphNode{ID: apiID, Type: "api", Label: "API", Meta: map[string]string{"language": ""}})
		for _, ep := range env.APIEndpoints {
			epID := ep.ID
			g.AddNode(GraphNode{
				ID:    epID,
				Type:  "endpoint",
				Label: ep.Method + " " + ep.Path,
				Meta: map[string]string{
					"language": "",
					"handler":  ep.HandlerFile,
				},
			})
			if g.FindNode(ep.ComponentID) != nil {
				g.AddEdge(GraphEdge{ID: fmt.Sprintf("edge-api-%s", ep.ID), Source: ep.ComponentID, Target: epID, Kind: "api-route", Label: "exposes"})
			}
		}
	}

	return g
}
