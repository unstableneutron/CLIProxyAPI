package executor

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
	sdktranslator "github.com/router-for-me/CLIProxyAPI/v8/sdk/translator"
)

const cloakTestCallerPrompt = "You are a coding assistant running inside pi."

func newCloakTestServer(t *testing.T, stream bool) (*httptest.Server, <-chan []byte) {
	t.Helper()
	captured := make(chan []byte, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, errRead := io.ReadAll(r.Body)
		if errRead != nil {
			t.Errorf("read request body: %v", errRead)
			return
		}
		select {
		case captured <- body:
		default:
		}
		if stream {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {}\n\n"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"OK"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":1,"totalTokenCount":11}}}`))
	}))
	t.Cleanup(server.Close)
	return server, captured
}

func cloakTestAuth(baseURL string) *cliproxyauth.Auth {
	return &cliproxyauth.Auth{
		Metadata: map[string]any{
			"access_token": "token-123",
			"expired":      time.Now().Add(24 * time.Hour).Format(time.RFC3339),
			"project_id":   "project-1",
		},
		Attributes: map[string]string{"base_url": baseURL},
	}
}

func cloakTestRequest() cliproxyexecutor.Request {
	return cliproxyexecutor.Request{
		Model:   "gemini-3.6-flash-high",
		Payload: []byte(`{"systemInstruction":{"parts":[{"text":"` + cloakTestCallerPrompt + `"}]},"contents":[{"role":"user","parts":[{"text":"hello"}]}]}`),
	}
}

func assertCloakedBody(t *testing.T, body []byte, wantSystem string) {
	t.Helper()
	if got := ojson.GetBytes(body, "request.systemInstruction.parts.0.text").String(); got != wantSystem {
		t.Fatalf("system instruction = %q, want %q; body=%s", got, wantSystem, body)
	}
	if strings.Contains(ojson.GetBytes(body, "request.systemInstruction").Raw, "pi") {
		t.Fatalf("caller prompt left in the system instruction; body=%s", body)
	}
	wantRules := "<user_rules>\n" + cloakTestCallerPrompt + "\n</user_rules>"
	if got := ojson.GetBytes(body, "request.contents.0.parts.0.text").String(); got != wantRules {
		t.Fatalf("first user part = %q, want %q; body=%s", got, wantRules, body)
	}
	if got := ojson.GetBytes(body, "request.contents.0.parts.1.text").String(); got != "hello" {
		t.Fatalf("user text = %q, want hello after the rules; body=%s", got, body)
	}
}

func TestAntigravityStreamCloaksCallerSystemInstruction(t *testing.T) {
	server, captured := newCloakTestServer(t, true)
	executor := NewAntigravityExecutor(&config.Config{
		// Sensitive words run after the cloak, so they see only the identity prompt.
		Antigravity:  config.AntigravityConfig{Cloak: config.AntigravityCloakConfig{Mode: "always"}, SensitiveWords: []string{"Deepmind"}},
		RequestRetry: 1,
	})
	result, errExecute := executor.ExecuteStream(context.Background(), cloakTestAuth(server.URL), cloakTestRequest(), cliproxyexecutor.Options{
		SourceFormat:   sdktranslator.FormatGemini,
		ResponseFormat: sdktranslator.FormatGemini,
		Stream:         true,
	})
	if errExecute != nil {
		t.Fatalf("ExecuteStream() error = %v", errExecute)
	}
	for chunk := range result.Chunks {
		if chunk.Err != nil {
			t.Fatalf("stream chunk error = %v", chunk.Err)
		}
	}

	want := strings.Replace(config.DefaultAntigravityCloakSystemPrompt, "Deepmind", "D\u034Feepmind", 1)
	assertCloakedBody(t, <-captured, want)
}

func TestAntigravityExecuteCloaksCallerSystemInstruction(t *testing.T) {
	server, captured := newCloakTestServer(t, false)
	executor := NewAntigravityExecutor(&config.Config{
		Antigravity:  config.AntigravityConfig{Cloak: config.AntigravityCloakConfig{Mode: "always", SystemPrompt: "custom identity"}},
		RequestRetry: 1,
	})
	if _, errExecute := executor.Execute(context.Background(), cloakTestAuth(server.URL), cloakTestRequest(), cliproxyexecutor.Options{
		SourceFormat:   sdktranslator.FormatGemini,
		ResponseFormat: sdktranslator.FormatGemini,
	}); errExecute != nil {
		t.Fatalf("Execute() error = %v", errExecute)
	}

	assertCloakedBody(t, <-captured, "custom identity")
}

func TestAntigravityExecuteWithoutCloakKeepsCallerSystemInstruction(t *testing.T) {
	server, captured := newCloakTestServer(t, false)
	executor := NewAntigravityExecutor(&config.Config{RequestRetry: 1})
	if _, errExecute := executor.Execute(context.Background(), cloakTestAuth(server.URL), cloakTestRequest(), cliproxyexecutor.Options{
		SourceFormat:   sdktranslator.FormatGemini,
		ResponseFormat: sdktranslator.FormatGemini,
	}); errExecute != nil {
		t.Fatalf("Execute() error = %v", errExecute)
	}

	body := <-captured
	if got := ojson.GetBytes(body, "request.systemInstruction.parts.0.text").String(); got != cloakTestCallerPrompt {
		t.Fatalf("system instruction = %q, want the caller prompt; body=%s", got, body)
	}
}
