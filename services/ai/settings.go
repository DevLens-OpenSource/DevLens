package main

import (
	"fmt"
	"sync"
)

// Settings holds runtime-configured AI provider settings.
// The API key is stored in memory only and is never serialized in responses,
// logs, or reports.
type Settings struct {
	Enabled     bool
	Provider    string
	Model       string
	APIKey      string
	BaseURL     string // configurable endpoint (openai-compatible, azure, ollama)
	Deployment  string // Azure deployment name
	APIVersion  string // Azure API version
}

// ProviderConfig returns the connection config for this setting.
func (c Settings) ProviderConfig() ProviderConfig {
	return ProviderConfig{
		APIKey:     c.APIKey,
		BaseURL:    c.BaseURL,
		Deployment: c.Deployment,
		APIVersion: c.APIVersion,
	}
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
	m, ok := providers[c.Provider]
	if !ok {
		return unknownProviderError{Provider: c.Provider}
	}
	// Ollama is local and does not require a key. All other providers do.
	if m.info.RequiresKey && c.APIKey == "" {
		return errNoKey
	}
	// Providers that require a configurable endpoint must have one.
	if m.info.RequiresBaseURL && c.BaseURL == "" {
		return fmt.Errorf("provider %s requires a base URL", c.Provider)
	}
	return nil
}

func NewMemorySettingsStore(defaults Config) *MemorySettingsStore {
	return &MemorySettingsStore{cfg: Settings{
		Enabled:     defaults.Enabled,
		Provider:    defaults.Provider,
		Model:       defaults.Model,
		APIKey:      defaults.APIKey,
		BaseURL:     defaults.BaseURL,
		Deployment:  defaults.Deployment,
		APIVersion:  defaults.APIVersion,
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
