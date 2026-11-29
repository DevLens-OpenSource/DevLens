package main

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/devlens/shared/db"
	"github.com/devlens/infrawise/domain"
)

// ReportStore persists InfraWise reports.
type ReportStore interface {
	Save(r *domain.InfraWiseReport) error
	Get(id string) (*domain.InfraWiseReport, bool)
	Ready() error
}

// pgReportStore persists reports in PostgreSQL.
type pgReportStore struct {
	pool *sql.DB
}

var reportMigrations = []string{
	`CREATE TABLE IF NOT EXISTS infra_reports (
		id TEXT PRIMARY KEY,
		job_id TEXT,
		ir_id TEXT,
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

func (s *pgReportStore) Save(r *domain.InfraWiseReport) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = s.pool.ExecContext(context.Background(), `
		INSERT INTO infra_reports (id, job_id, ir_id, report)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET report = EXCLUDED.report
	`, r.ReportID, r.JobID, r.IRID, b)
	return err
}

func (s *pgReportStore) Get(id string) (*domain.InfraWiseReport, bool) {
	var b []byte
	err := s.pool.QueryRowContext(context.Background(), `
		SELECT report FROM infra_reports WHERE id = $1
	`, id).Scan(&b)
	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	var r domain.InfraWiseReport
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, false
	}
	return &r, true
}

func (s *pgReportStore) Ready() error {
	return db.Ping(s.pool)
}
