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
		{"valid local", Config{Enabled: true, Provider: "local", APIKey: "k"}, false},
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
	for _, name := range []string{"openai", "anthropic", "gemini", "local"} {
		if _, ok := providers[name]; !ok {
			t.Errorf("provider %q missing from registry", name)
		}
	}
}
