package config

import "testing"

func TestAntigravityCloakParsesInBothLayouts(t *testing.T) {
	layouts := map[string]string{
		"legacy": "antigravity:\n  cloak:\n    mode: Always\n    system-prompt: custom\n",
		"v8":     "oauth:\n  providers:\n    antigravity:\n      cloak:\n        mode: always\n        system-prompt: custom\n",
	}
	for name, raw := range layouts {
		t.Run(name, func(t *testing.T) {
			cfg, errParse := ParseConfigBytes([]byte(raw))
			if errParse != nil {
				t.Fatalf("ParseConfigBytes() error = %v", errParse)
			}
			if !cfg.Antigravity.Cloak.Enabled() {
				t.Fatalf("cloak = %+v, want enabled", cfg.Antigravity.Cloak)
			}
			if got := cfg.Antigravity.Cloak.ResolvedSystemPrompt(); got != "custom" {
				t.Fatalf("system prompt = %q, want custom", got)
			}
		})
	}
}

func TestAntigravityCloakDefaults(t *testing.T) {
	var cloak AntigravityCloakConfig
	if cloak.Enabled() {
		t.Fatal("cloak must be off by default")
	}
	if got := cloak.ResolvedSystemPrompt(); got != DefaultAntigravityCloakSystemPrompt {
		t.Fatalf("system prompt = %q, want the default", got)
	}
	if (AntigravityCloakConfig{Mode: "never"}).Enabled() {
		t.Fatal("mode never must not cloak")
	}
}
