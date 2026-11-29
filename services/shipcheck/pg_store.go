package main

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/devlens/shared/db"
)

// ReportStore persists ShipCheck analysis results.
type ReportStore interface {
	Save(res *analyzeResult) error
	Get(id string) (*analyzeResult, bool)
	Ready() error
}

// pgReportStore persists reports in PostgreSQL.
type pgReportStore struct {
	pool *sql.DB
}

var reportMigrations = []string{
	`CREATE TABLE IF NOT EXISTS shipcheck_reports (
		id TEXT PRIMARY KEY,
		job_id TEXT,
		report JSONB NOT NULL,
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

func (s *pgReportStore) Save(res *analyzeResult) error {
	b, err := json.Marshal(res)
	if err != nil {
		return err
	}
	_, err = s.pool.ExecContext(context.Background(), `
		INSERT INTO shipcheck_reports (id, job_id, report)
		VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE SET report = EXCLUDED.report
	`, res.ReportID, "", b)
	return err
}

func (s *pgReportStore) Get(id string) (*analyzeResult, bool) {
	var b []byte
	err := s.pool.QueryRowContext(context.Background(), `
		SELECT report FROM shipcheck_reports WHERE id = $1
	`, id).Scan(&b)
	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	var res analyzeResult
	if err := json.Unmarshal(b, &res); err != nil {
		return nil, false
	}
	return &res, true
}

func (s *pgReportStore) Ready() error {
	return db.Ping(s.pool)
}
