package main

import (
	"sync"
)

// GraphStore persists assembled graphs.
type GraphStore interface {
	Save(g *Graph) error
	Get(id string) (*Graph, bool)
}

// MemoryGraphStore is an in-memory implementation.
type MemoryGraphStore struct {
	mu   sync.Mutex
	graphs map[string]*Graph
}

func NewMemoryGraphStore() *MemoryGraphStore {
	return &MemoryGraphStore{graphs: make(map[string]*Graph)}
}

func (s *MemoryGraphStore) Save(g *Graph) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.graphs[g.ID] = g
	return nil
}

func (s *MemoryGraphStore) Get(id string) (*Graph, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.graphs[id]
	return g, ok
}
