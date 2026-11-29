package main

import (
	"os"
	"strings"
)

// Config is the AI service configuration. It is loaded from the
// environment at startup and is never persisted to reports or logs.
type Config struct {
	Enabled  bool
	Provider string
	Model    string
	APIKey   string
}

// LoadConfig reads AI configuration from environment variables.
// The API key is read in-process only; it is never logged or exposed.
func LoadConfig() Config {
	return Config{
		Enabled:  os.Getenv("DEVLENS_AI_ENABLED") == "true",
		Provider: strings.ToLower(strings.TrimSpace(os.Getenv("DEVLENS_AI_PROVIDER"))),
		Model:    strings.TrimSpace(os.Getenv("DEVLENS_AI_MODEL")),
		APIKey:   strings.TrimSpace(os.Getenv("DEVLENS_AI_API_KEY")),
	}
}

// Validate returns an error if the configuration is inconsistent.
func (c Config) Validate() error {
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
