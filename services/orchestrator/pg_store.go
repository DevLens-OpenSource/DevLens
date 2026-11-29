package main

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/devlens/shared/db"
)

// pgJobStore persists jobs in PostgreSQL. The full job is stored as JSON
// for schema flexibility, with id/status as queryable columns.
type pgJobStore struct {
	pool *sql.DB
}

var jobMigrations = []string{
	`CREATE TABLE IF NOT EXISTS jobs (
		id TEXT PRIMARY KEY,
		status TEXT NOT NULL,
		progress DOUBLE PRECISION NOT NULL DEFAULT 0,
		source JSONB NOT NULL,
		created_at TIMESTAMPTZ NOT NULL,
		updated_at TIMESTAMPTZ NOT NULL,
		steps JSONB,
		errors JSONB,
		result JSONB
	)`,
}

// NewPGJobStore opens a connection and ensures the schema exists.
func NewPGJobStore(cfg db.Config) (*pgJobStore, error) {
	pool, err := db.Open(cfg)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(pool, jobMigrations); err != nil {
		return nil, err
	}
	return &pgJobStore{pool: pool}, nil
}

func (s *pgJobStore) Create(job *Job) error {
	return s.upsert(job)
}

func (s *pgJobStore) Update(job *Job) error {
	return s.upsert(job)
}

func (s *pgJobStore) upsert(job *Job) error {
	src, _ := json.Marshal(job.Source)
	steps, _ := json.Marshal(job.Steps)
	errs, _ := json.Marshal(job.Errors)
	var res []byte
	if job.Result != nil {
		res, _ = json.Marshal(job.Result)
	}
	_, err := s.pool.ExecContext(context.Background(), `
		INSERT INTO jobs (id, status, progress, source, created_at, updated_at, steps, errors, result)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO UPDATE SET
			status = EXCLUDED.status,
			progress = EXCLUDED.progress,
			source = EXCLUDED.source,
			updated_at = EXCLUDED.updated_at,
			steps = EXCLUDED.steps,
			errors = EXCLUDED.errors,
			result = EXCLUDED.result
	`,
		job.ID, string(job.Status), job.Progress, src, job.CreatedAt, job.UpdatedAt,
		nullIfEmpty(steps), nullIfEmpty(errs), nullIfEmpty(res),
	)
	return err
}

func (s *pgJobStore) Get(id string) (*Job, bool) {
	job := &Job{}
	var src, steps, errs, res []byte
	var status string
	err := s.pool.QueryRowContext(context.Background(), `
		SELECT id, status, progress, source, created_at, updated_at, steps, errors, result
		FROM jobs WHERE id = $1
	`, id).Scan(
		&job.ID, &status, &job.Progress, &src, &job.CreatedAt, &job.UpdatedAt,
		&steps, &errs, &res,
	)
	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	job.Status = JobStatus(status)
	_ = json.Unmarshal(src, &job.Source)
	if len(steps) > 0 {
		_ = json.Unmarshal(steps, &job.Steps)
	}
	if len(errs) > 0 {
		_ = json.Unmarshal(errs, &job.Errors)
	}
	if len(res) > 0 {
		job.Result = &JobResult{}
		_ = json.Unmarshal(res, job.Result)
	}
	return job, true
}

func (s *pgJobStore) List() []*Job {
	rows, err := s.pool.QueryContext(context.Background(), `
		SELECT id, status, progress, source, created_at, updated_at, steps, errors, result
		FROM jobs ORDER BY created_at DESC
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []*Job
	for rows.Next() {
		job := &Job{}
		var src, steps, errs, res []byte
		var status string
		if err := rows.Scan(
			&job.ID, &status, &job.Progress, &src, &job.CreatedAt, &job.UpdatedAt,
			&steps, &errs, &res,
		); err != nil {
			continue
		}
		job.Status = JobStatus(status)
		_ = json.Unmarshal(src, &job.Source)
		if len(steps) > 0 {
			_ = json.Unmarshal(steps, &job.Steps)
		}
		if len(errs) > 0 {
			_ = json.Unmarshal(errs, &job.Errors)
		}
		if len(res) > 0 {
			job.Result = &JobResult{}
			_ = json.Unmarshal(res, job.Result)
		}
		out = append(out, job)
	}
	return out
}

func nullIfEmpty(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

// Ready reports whether the backing database is reachable.
func (s *pgJobStore) Ready() error {
	return db.Ping(s.pool)
}

