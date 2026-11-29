package main

import (
	"context"
	"database/sql"

	"github.com/devlens/shared/db"
)

// pgSettingsStore persists AI runtime settings in PostgreSQL.
// The API key is stored server-side only and is never returned by any API.
type pgSettingsStore struct {
	pool *sql.DB
}

var settingsMigrations = []string{
	`CREATE TABLE IF NOT EXISTS ai_settings (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		enabled BOOLEAN NOT NULL DEFAULT false,
		provider TEXT NOT NULL DEFAULT '',
		model TEXT NOT NULL DEFAULT '',
		api_key TEXT NOT NULL DEFAULT ''
	)`,
}

func NewPGSettingsStore(cfg db.Config) (*pgSettingsStore, error) {
	pool, err := db.Open(cfg)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(pool, settingsMigrations); err != nil {
		return nil, err
	}
	return &pgSettingsStore{pool: pool}, nil
}

func (s *pgSettingsStore) Load() Settings {
	var st Settings
	err := s.pool.QueryRowContext(context.Background(), `
		SELECT enabled, provider, model, api_key FROM ai_settings WHERE id = 1
	`).Scan(&st.Enabled, &st.Provider, &st.Model, &st.APIKey)
	if err == sql.ErrNoRows {
		return Settings{}
	}
	return st
}

func (s *pgSettingsStore) Save(cfg Settings) error {
	_, err := s.pool.ExecContext(context.Background(), `
		INSERT INTO ai_settings (id, enabled, provider, model, api_key)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			provider = EXCLUDED.provider,
			model = EXCLUDED.model,
			api_key = EXCLUDED.api_key
	`, cfg.Enabled, cfg.Provider, cfg.Model, cfg.APIKey)
	return err
}
