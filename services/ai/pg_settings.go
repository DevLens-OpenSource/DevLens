package main

import (
	"context"
	"database/sql"
	"encoding/hex"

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
		api_key TEXT NOT NULL DEFAULT '',
		base_url TEXT NOT NULL DEFAULT '',
		deployment TEXT NOT NULL DEFAULT '',
		api_version TEXT NOT NULL DEFAULT ''
	)`,
	`CREATE TABLE IF NOT EXISTS ai_secrets (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		secret_key TEXT NOT NULL
	)`,
	// Additive migration for databases created before the provider-config
	// fields existed. Kept idempotent for fresh installs.
	`ALTER TABLE ai_settings ADD COLUMN IF NOT EXISTS base_url TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE ai_settings ADD COLUMN IF NOT EXISTS deployment TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE ai_settings ADD COLUMN IF NOT EXISTS api_version TEXT NOT NULL DEFAULT ''`,
}

func NewPGSettingsStore(cfg db.Config, secretKey string) (*pgSettingsStore, error) {
	pool, err := db.Open(cfg)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(pool, settingsMigrations); err != nil {
		return nil, err
	}

	key, err := resolveSecretKey(pool, secretKey)
	if err != nil {
		return nil, err
	}
	return &pgSettingsStore{pool: pool, key: key}, nil
}

// resolveSecretKey returns the master encryption key. If the operator supplied
// DEVLENS_SECRET_KEY, it is used. Otherwise a random key is generated once and
// persisted so restarts reuse it (otherwise stored keys become unreadable).
func resolveSecretKey(pool *sql.DB, secretKey string) ([]byte, error) {
	if secretKey != "" {
		return crypto.SecretKey(secretKey)
	}

	// Try to load a previously auto-generated key.
	var storedKey string
	err := pool.QueryRowContext(context.Background(), `
		SELECT secret_key FROM ai_secrets WHERE id = 1
	`).Scan(&storedKey)
	if err == nil && storedKey != "" {
		if key, kerr := crypto.SecretKey(storedKey); kerr == nil {
			return key, nil
		}
	}
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	// Generate and persist a new key.
	key, err := crypto.RandomKey()
	if err != nil {
		return nil, err
	}
	_, err = pool.ExecContext(context.Background(), `
		INSERT INTO ai_secrets (id, secret_key) VALUES (1, $1)
		ON CONFLICT (id) DO UPDATE SET secret_key = EXCLUDED.secret_key
	`, hex.EncodeToString(key))
	if err != nil {
		return nil, err
	}
	return key, nil
}

func (s *pgSettingsStore) Load() Settings {
	var st Settings
	var encKey string
	err := s.pool.QueryRowContext(context.Background(), `
		SELECT enabled, provider, model, api_key, base_url, deployment, api_version
		FROM ai_settings WHERE id = 1
	`).Scan(&st.Enabled, &st.Provider, &st.Model, &encKey, &st.BaseURL, &st.Deployment, &st.APIVersion)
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
		INSERT INTO ai_settings (id, enabled, provider, model, api_key, base_url, deployment, api_version)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			provider = EXCLUDED.provider,
			model = EXCLUDED.model,
			api_key = EXCLUDED.api_key,
			base_url = EXCLUDED.base_url,
			deployment = EXCLUDED.deployment,
			api_version = EXCLUDED.api_version
	`, cfg.Enabled, cfg.Provider, cfg.Model, encKey, cfg.BaseURL, cfg.Deployment, cfg.APIVersion)
	return err
}

// Ready reports whether the backing database is reachable.
func (s *pgSettingsStore) Ready() error {
	return db.Ping(s.pool)
}
