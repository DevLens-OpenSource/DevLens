package main

import (
	"sync"
)

// Settings holds runtime-configured AI provider settings.
// The API key is stored in memory only and is never serialized in responses,
// logs, or reports.
type Settings struct {
	Enabled  bool
	Provider string
	Model    string
	APIKey   string
}

// SettingsStore keeps the runtime AI configuration.
type SettingsStore interface {
	Load() Settings
	Save(Settings) error
}

// MemorySettingsStore is an in-memory store initialized from environment
// defaults. In production this would be backed by PostgreSQL.
type MemorySettingsStore struct {
	mu sync.Mutex
	cfg Settings
}

// Validate returns an error if the runtime settings are inconsistent.
func (c Settings) Validate() error {
	if !c.Enabled {
		return nil
	}
	if c.Provider == "" {
		return errNoProvider
	}
	if c.APIKey == "" {
		return errNoKey
	}
	if _, ok := providers[c.Provider]; !ok {
		return unknownProviderError{Provider: c.Provider}
	}
	return nil
}

func NewMemorySettingsStore(defaults Config) *MemorySettingsStore {
	return &MemorySettingsStore{cfg: Settings{
		Enabled:  defaults.Enabled,
		Provider: defaults.Provider,
		Model:    defaults.Model,
		APIKey:   defaults.APIKey,
	}}
}

func (s *MemorySettingsStore) Load() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

func (s *MemorySettingsStore) Save(cfg Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg = cfg
	return nil
}
