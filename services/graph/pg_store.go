package main

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/devlens/shared/db"
)

// pgGraphStore persists assembled graphs in PostgreSQL.
type pgGraphStore struct {
	pool *sql.DB
}

var graphMigrations = []string{
	`CREATE TABLE IF NOT EXISTS graphs (
		id TEXT PRIMARY KEY,
		nodes JSONB NOT NULL,
		edges JSONB NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
}

func NewPGGraphStore(cfg db.Config) (*pgGraphStore, error) {
	pool, err := db.Open(cfg)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(pool, graphMigrations); err != nil {
		return nil, err
	}
	return &pgGraphStore{pool: pool}, nil
}

func (s *pgGraphStore) Save(g *Graph) error {
	nodes, _ := json.Marshal(g.Nodes)
	edges, _ := json.Marshal(g.Edges)
	_, err := s.pool.ExecContext(context.Background(), `
		INSERT INTO graphs (id, nodes, edges) VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE SET nodes = EXCLUDED.nodes, edges = EXCLUDED.edges
	`, g.ID, nodes, edges)
	return err
}

func (s *pgGraphStore) Get(id string) (*Graph, bool) {
	g := &Graph{ID: id}
	var nodes, edges []byte
	err := s.pool.QueryRowContext(context.Background(), `
		SELECT nodes, edges FROM graphs WHERE id = $1
	`, id).Scan(&nodes, &edges)
	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	_ = json.Unmarshal(nodes, &g.Nodes)
	_ = json.Unmarshal(edges, &g.Edges)
	return g, true
}

// Ready reports whether the backing database is reachable.
func (s *pgGraphStore) Ready() error {
	return db.Ping(s.pool)
}
