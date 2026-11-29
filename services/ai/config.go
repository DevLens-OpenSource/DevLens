package main

import (
	"fmt"
	"os"
	"strings"
)

// Config is the AI service configuration. It is loaded from the
// environment at startup and is never persisted to reports or logs.
type Config struct {
	Enabled     bool
	Provider    string
	Model       string
	APIKey      string
	BaseURL     string
	Deployment  string
	APIVersion  string
}

// LoadConfig reads AI configuration from environment variables.
// The API key is read in-process only; it is never logged or exposed.
func LoadConfig() Config {
	return Config{
		Enabled:     os.Getenv("DEVLENS_AI_ENABLED") == "true",
		Provider:    strings.ToLower(strings.TrimSpace(os.Getenv("DEVLENS_AI_PROVIDER"))),
		Model:       strings.TrimSpace(os.Getenv("DEVLENS_AI_MODEL")),
		APIKey:      strings.TrimSpace(os.Getenv("DEVLENS_AI_API_KEY")),
		BaseURL:     strings.TrimSpace(os.Getenv("DEVLENS_AI_BASE_URL")),
		Deployment:  strings.TrimSpace(os.Getenv("DEVLENS_AI_DEPLOYMENT")),
		APIVersion:  strings.TrimSpace(os.Getenv("DEVLENS_AI_API_VERSION")),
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
	m, ok := providers[c.Provider]
	if !ok {
		return unknownProviderError{Provider: c.Provider}
	}
	if m.info.RequiresKey && c.APIKey == "" {
		return errNoKey
	}
	if m.info.RequiresBaseURL && c.BaseURL == "" {
		return fmt.Errorf("provider %s requires a base URL", c.Provider)
	}
	return nil
}
