package main

import (
	"context"
	"database/sql"

	"github.com/devlens/shared/crypto"
	"github.com/devlens/shared/db"
)

// pgSettingsStore persists AI runtime settings in PostgreSQL.
// The API key is stored server-side, encrypted at rest with AES-256-GCM,
// and is never returned by any API.
type pgSettingsStore struct {
	pool *sql.DB
	key  []byte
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

func NewPGSettingsStore(cfg db.Config, secretKey string) (*pgSettingsStore, error) {
	pool, err := db.Open(cfg)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(pool, settingsMigrations); err != nil {
		return nil, err
	}
	key, err := crypto.SecretKey(secretKey)
	if err != nil {
		return nil, err
	}
	return &pgSettingsStore{pool: pool, key: key}, nil
}

func (s *pgSettingsStore) Load() Settings {
	var st Settings
	var encKey string
	err := s.pool.QueryRowContext(context.Background(), `
		SELECT enabled, provider, model, api_key FROM ai_settings WHERE id = 1
	`).Scan(&st.Enabled, &st.Provider, &st.Model, &encKey)
	if err == sql.ErrNoRows {
		return Settings{}
	}
	if err != nil {
		return Settings{}
	}
	if encKey != "" {
		if pt, err := crypto.Decrypt(s.key, encKey); err == nil {
			st.APIKey = pt
		}
	}
	return st
}

func (s *pgSettingsStore) Save(cfg Settings) error {
	encKey := ""
	if cfg.APIKey != "" {
		enc, err := crypto.Encrypt(s.key, cfg.APIKey)
		if err != nil {
			return err
		}
		encKey = enc
	}
	_, err := s.pool.ExecContext(context.Background(), `
		INSERT INTO ai_settings (id, enabled, provider, model, api_key)
		VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			provider = EXCLUDED.provider,
			model = EXCLUDED.model,
			api_key = EXCLUDED.api_key
	`, cfg.Enabled, cfg.Provider, cfg.Model, encKey)
	return err
}

// Ready reports whether the backing database is reachable.
func (s *pgSettingsStore) Ready() error {
	return db.Ping(s.pool)
}
