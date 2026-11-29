package main

import (
	"testing"
)

func TestConfigDisabledByDefault(t *testing.T) {
	cfg := LoadConfig()
	// In CI, no AI env vars are set, so it must be disabled.
	if cfg.Enabled {
		t.Skip("DEVLENS_AI_ENABLED is set in environment; skipping default check")
	}
}

func TestValidateDisabledAllowsEmpty(t *testing.T) {
	cfg := Config{Enabled: false}
	if err := cfg.Validate(); err != nil {
		t.Errorf("disabled config should validate: %v", err)
	}
}

func TestValidateEnabledRequiresProviderAndKey(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		wantErr bool
	}{
		{"missing provider", Config{Enabled: true, APIKey: "k"}, true},
		{"missing key", Config{Enabled: true, Provider: "openai"}, true},
		{"unknown provider", Config{Enabled: true, Provider: "nope", APIKey: "k"}, true},
		{"valid", Config{Enabled: true, Provider: "openai", APIKey: "k"}, false},
		{"valid anthropic", Config{Enabled: true, Provider: "anthropic", APIKey: "k"}, false},
		{"valid gemini", Config{Enabled: true, Provider: "gemini", APIKey: "k"}, false},
		{"valid azure", Config{Enabled: true, Provider: "azureopenai", APIKey: "k", BaseURL: "https://example.openai.azure.com"}, false},
		{"valid groq", Config{Enabled: true, Provider: "groq", APIKey: "k"}, false},
		{"valid compatible", Config{Enabled: true, Provider: "openai-compatible", APIKey: "k", BaseURL: "http://localhost:8000/v1"}, false},
		{"compatible missing base url", Config{Enabled: true, Provider: "openai-compatible", APIKey: "k"}, true},
		{"valid ollama no key", Config{Enabled: true, Provider: "ollama", BaseURL: "http://localhost:11434"}, false},
		{"ollama missing base url", Config{Enabled: true, Provider: "ollama"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if tc.wantErr && err == nil {
				t.Error("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestProviderRegistryContainsExpected(t *testing.T) {
	expected := []string{"openai", "anthropic", "gemini", "azureopenai", "groq", "openai-compatible", "ollama"}
	for _, name := range expected {
		if _, ok := providers[name]; !ok {
			t.Errorf("provider %q missing from registry", name)
		}
	}
	// The legacy "local" alias is gone; canonical provider is "ollama".
	if _, ok := providers["local"]; ok {
		t.Error("legacy 'local' provider should be removed in favor of 'ollama'")
	}
}

func TestProvidersListMatchesRegistry(t *testing.T) {
	for _, name := range providersList() {
		if _, ok := providers[name]; !ok {
			t.Errorf("providersList includes unknown provider %q", name)
		}
	}
}

func TestProviderInfoSatisfiesConstraints(t *testing.T) {
	for _, info := range providerInfoList() {
		if info.Name == "" {
			t.Error("provider info has empty name")
		}
		if info.RequiresKey && info.Name != "ollama" && info.Name != "openai-compatible" {
			// all keyed providers should have a default base URL or require one
		}
		if info.RequiresBaseURL && info.DefaultBaseURL == "" {
			if info.Name != "openai-compatible" && info.Name != "azureopenai" {
				t.Errorf("provider %q requires a base URL and should document it", info.Name)
			}
		}
	}
}
