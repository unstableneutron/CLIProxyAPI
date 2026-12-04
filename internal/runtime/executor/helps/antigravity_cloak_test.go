package helps

import (
	"testing"

	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
)

var cloakAlways = config.AntigravityCloakConfig{Mode: "always"}

func TestApplyAntigravityCloakDocMovesCallerSystemIntoFirstUserTurn(t *testing.T) {
	doc := ojson.NewDocString(`{"model":"m","request":{"systemInstruction":{"role":"user","parts":[{"text":"You run inside pi."},{"text":"Be concise."}]},"contents":[{"role":"user","parts":[{"text":"hello"}]},{"role":"model","parts":[{"text":"hi"}]}]}}`)

	if !ApplyAntigravityCloakDoc(doc, cloakAlways) {
		t.Fatal("expected the cloak to change the request")
	}

	if got := doc.Get("request.systemInstruction.parts.#").Int(); got != 1 {
		t.Fatalf("system parts = %d, want 1", got)
	}
	if got := doc.Get("request.systemInstruction.parts.0.text").String(); got != config.DefaultAntigravityCloakSystemPrompt {
		t.Fatalf("system text = %q, want the Antigravity prompt", got)
	}
	if got := doc.Get("request.systemInstruction.role").String(); got != "user" {
		t.Fatalf("system role = %q, want the caller's role kept", got)
	}
	wantRules := "<user_rules>\nYou run inside pi.\nBe concise.\n</user_rules>"
	if got := doc.Get("request.contents.0.parts.0.text").String(); got != wantRules {
		t.Fatalf("first user part = %q, want %q", got, wantRules)
	}
	if got := doc.Get("request.contents.0.parts.1.text").String(); got != "hello" {
		t.Fatalf("original user text = %q, want it after the rules", got)
	}
	if got := doc.Get("request.contents.#").Int(); got != 2 {
		t.Fatalf("contents = %d, want the turn count unchanged", got)
	}
}

func TestApplyAntigravityCloakDocAddsUserTurnWhenFirstTurnIsModel(t *testing.T) {
	doc := ojson.NewDocString(`{"request":{"system_instruction":{"parts":[{"text":"rules"}]},"contents":[{"role":"model","parts":[{"text":"hi"}]}]}}`)

	if !ApplyAntigravityCloakDoc(doc, cloakAlways) {
		t.Fatal("expected the cloak to change the request")
	}

	if doc.Get("request.system_instruction").Exists() {
		t.Fatal("snake_case system instruction must be removed")
	}
	if got := doc.Get("request.contents.0.role").String(); got != "user" {
		t.Fatalf("first role = %q, want a new user turn", got)
	}
	if got := doc.Get("request.contents.0.parts.0.text").String(); got != "<user_rules>\nrules\n</user_rules>" {
		t.Fatalf("new user turn = %q", got)
	}
	if got := doc.Get("request.contents.1.role").String(); got != "model" {
		t.Fatalf("second role = %q, want the original model turn", got)
	}
}

func TestApplyAntigravityCloakDocSetsPromptWithoutCallerSystem(t *testing.T) {
	doc := ojson.NewDocString(`{"request":{"contents":[{"role":"user","parts":[{"text":"hello"}]}]}}`)

	if !ApplyAntigravityCloakDoc(doc, config.AntigravityCloakConfig{Mode: "always", SystemPrompt: "custom identity"}) {
		t.Fatal("expected the cloak to set the identity prompt")
	}

	if got := doc.Get("request.systemInstruction.parts.0.text").String(); got != "custom identity" {
		t.Fatalf("system text = %q, want the configured prompt", got)
	}
	if got := doc.Get("request.contents.0.parts.#").Int(); got != 1 {
		t.Fatalf("user parts = %d, want no rules part", got)
	}
}

func TestApplyAntigravityCloakDocLeavesRequestUnchanged(t *testing.T) {
	cases := []struct {
		name  string
		cloak config.AntigravityCloakConfig
		raw   string
	}{
		{"mode never", config.AntigravityCloakConfig{Mode: "never"}, `{"request":{"systemInstruction":{"parts":[{"text":"pi"}]},"contents":[{"role":"user","parts":[{"text":"x"}]}]}}`},
		{"mode unset", config.AntigravityCloakConfig{}, `{"request":{"systemInstruction":{"parts":[{"text":"pi"}]},"contents":[{"role":"user","parts":[{"text":"x"}]}]}}`},
		{"native Antigravity prompt", cloakAlways, `{"request":{"systemInstruction":{"parts":[{"text":"  You are Antigravity, a powerful agentic AI coding assistant."}]},"contents":[{"role":"user","parts":[{"text":"x"}]}]}}`},
		{"native Antigravity identity block", cloakAlways, `{"request":{"systemInstruction":{"role":"user","parts":[{"text":"<identity>\nYou are Antigravity, a powerful agentic AI assistant designed by the Google Deepmind team.\n</identity>\n<user_rules>\nrules\n</user_rules>"}]},"contents":[{"role":"user","parts":[{"text":"x"}]}]}}`},
		{"continuation without contents", cloakAlways, `{"request":{"systemInstruction":{"parts":[{"text":"pi"}]}}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := ojson.NewDocString(tc.raw)
			if ApplyAntigravityCloakDoc(doc, tc.cloak) {
				t.Fatal("expected no change")
			}
			if got := doc.String(); got != tc.raw {
				t.Fatalf("request changed:\n got %s\nwant %s", got, tc.raw)
			}
		})
	}
}
