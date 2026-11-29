package main

import (
	"net/http"

	serr "github.com/devlens/shared/errors"
	"github.com/devlens/shared/httpx"
	"github.com/devlens/shared/logging"
)

// App wires graph service dependencies.
type App struct {
	store GraphStore
	log   *logging.Logger
}

func (a *App) handleGetGraph(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	g, ok := a.store.Get(id)
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "graph not found"))
		return
	}

	// Optional filters.
	kind := r.URL.Query().Get("type")
	language := r.URL.Query().Get("language")
	q := r.URL.Query().Get("q")

	nodes := g.FilterNodes(kind, language, q)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"graphId": g.ID,
		"nodes":   nodes,
		"edges":   g.Edges,
	}, nil)
}

func (a *App) handleGetNode(w http.ResponseWriter, r *http.Request) {
	graphID := r.PathValue("id")
	nodeID := r.PathValue("nodeId")
	g, ok := a.store.Get(graphID)
	if !ok {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "graph not found"))
		return
	}
	n := g.FindNode(nodeID)
	if n == nil {
		httpx.WriteError(w, serr.New(serr.CodeNotFound, "node not found"))
		return
	}

	// Incoming and outgoing edges for this node.
	var incoming, outgoing []GraphEdge
	for _, e := range g.Edges {
		if e.Target == nodeID {
			incoming = append(incoming, e)
		}
		if e.Source == nodeID {
			outgoing = append(outgoing, e)
		}
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"node":     n,
		"incoming": incoming,
		"outgoing": outgoing,
	}, nil)
}
