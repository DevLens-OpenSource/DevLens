package main

import (
	"context"
	"database/sql"

	"github.com/devlens/shared/db"
)

// pgReportStore persists generated reports in PostgreSQL.
type pgReportStore struct {
	pool *sql.DB
}

var reportMigrations = []string{
	`CREATE TABLE IF NOT EXISTS reports (
		id TEXT PRIMARY KEY,
		format TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
}

func NewPGReportStore(cfg db.Config) (*pgReportStore, error) {
	pool, err := db.Open(cfg)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(pool, reportMigrations); err != nil {
		return nil, err
	}
	return &pgReportStore{pool: pool}, nil
}

func (s *pgReportStore) Save(r *Report) error {
	_, err := s.pool.ExecContext(context.Background(), `
		INSERT INTO reports (id, format, content) VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE SET format = EXCLUDED.format, content = EXCLUDED.content
	`, r.ID, r.Format, r.Content)
	return err
}

func (s *pgReportStore) Get(id string) (*Report, bool) {
	r := &Report{}
	err := s.pool.QueryRowContext(context.Background(), `
		SELECT id, format, content FROM reports WHERE id = $1
	`, id).Scan(&r.ID, &r.Format, &r.Content)
	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	return r, true
}

// Ready reports whether the backing database is reachable.
func (s *pgReportStore) Ready() error {
	return db.Ping(s.pool)
}
