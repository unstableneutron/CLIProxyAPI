package config

import "strings"

// DefaultAntigravityCloakSystemPrompt is the Antigravity identity prompt that
// cloaked requests send as their system instruction: the <identity> block of the
// Antigravity 1.5.24 CLI (hub 2.38).
const DefaultAntigravityCloakSystemPrompt = `<identity>
You are Antigravity, a powerful agentic AI assistant designed by the Google Deepmind team.
You are working with a USER to solve their task.
The USER will send you requests, which you must always prioritize addressing. User requests are enclosed within <USER_REQUEST> tags.
</identity>`

// AntigravityCloakConfig makes requests from other clients carry the Antigravity
// identity prompt. The upstream rejects third-party agent prompts in the system
// instruction, so a cloaked request moves the caller's system text into the
// first user turn instead.
type AntigravityCloakConfig struct {
	// Mode is "never" (default) or "always".
	Mode string `yaml:"mode,omitempty" json:"mode,omitempty"`

	// SystemPrompt replaces DefaultAntigravityCloakSystemPrompt when set.
	SystemPrompt string `yaml:"system-prompt,omitempty" json:"system-prompt,omitempty"`
}

// Enabled reports whether requests are cloaked.
func (c AntigravityCloakConfig) Enabled() bool {
	return strings.EqualFold(strings.TrimSpace(c.Mode), "always")
}

// ResolvedSystemPrompt returns the identity prompt that cloaked requests send.
func (c AntigravityCloakConfig) ResolvedSystemPrompt() string {
	if prompt := strings.TrimSpace(c.SystemPrompt); prompt != "" {
		return prompt
	}
	return DefaultAntigravityCloakSystemPrompt
}
