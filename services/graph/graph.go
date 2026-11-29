package main

// GraphNode is a node in the architecture graph.
type GraphNode struct {
	ID    string            `json:"id"`
	Type  string            `json:"type"`
	Label string            `json:"label"`
	Meta  map[string]string `json:"meta,omitempty"`
}

// GraphEdge is a directed relationship between two nodes.
type GraphEdge struct {
	ID     string            `json:"id"`
	Source string            `json:"source"`
	Target string            `json:"target"`
	Kind   string            `json:"kind"`
	Label  string            `json:"label,omitempty"`
	Detail map[string]string `json:"detail,omitempty"`
}

// Graph is the assembled architecture graph for one job.
type Graph struct {
	ID    string      `json:"graphId"`
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

// NewGraph constructs an empty graph.
func NewGraph(id string) *Graph {
	return &Graph{ID: id, Nodes: []GraphNode{}, Edges: []GraphEdge{}}
}

// AddNode appends a node if not already present (by ID).
func (g *Graph) AddNode(n GraphNode) {
	for _, existing := range g.Nodes {
		if existing.ID == n.ID {
			return
		}
	}
	g.Nodes = append(g.Nodes, n)
}

// AddEdge appends an edge if not already present (by source+target+kind).
func (g *Graph) AddEdge(e GraphEdge) {
	for _, existing := range g.Edges {
		if existing.Source == e.Source && existing.Target == e.Target && existing.Kind == e.Kind {
			return
		}
	}
	g.Edges = append(g.Edges, e)
}

// FindNode returns a node reference by ID.
func (g *Graph) FindNode(id string) *GraphNode {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return &g.Nodes[i]
		}
	}
	return nil
}

// FilterNodes returns nodes matching all supplied filters.
// Empty filter values are ignored.
func (g *Graph) FilterNodes(kind, language, q string) []GraphNode {
	out := []GraphNode{}
	for _, n := range g.Nodes {
		if kind != "" && n.Type != kind {
			continue
		}
		if language != "" && n.Meta["language"] != language {
			continue
		}
		if q != "" && !containsFold(n.Label, q) {
			continue
		}
		out = append(out, n)
	}
	return out
}

func containsFold(haystack, needle string) bool {
	if len(needle) == 0 {
		return true
	}
	if len(needle) > len(haystack) {
		return false
	}
	// Simple case-insensitive substring.
	hl := toLower(haystack)
	nl := toLower(needle)
	for i := 0; i+len(nl) <= len(hl); i++ {
		if hl[i:i+len(nl)] == nl {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}
