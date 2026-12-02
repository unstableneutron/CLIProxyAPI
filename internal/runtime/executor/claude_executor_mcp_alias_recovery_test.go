package executor

import (
	"strings"
	"testing"

	"github.com/MoeForge/moego/ojson"
)

func aliasForOriginal(t *testing.T, reverseMap map[string]string, original string) string {
	t.Helper()
	for alias, orig := range reverseMap {
		if orig == original && alias != orig {
			return alias
		}
	}
	t.Fatalf("no alias allocated for %q in %v", original, reverseMap)
	return ""
}

func bareAlias(alias string) string {
	_, bare, _ := strings.Cut(strings.TrimPrefix(alias, "mcp__"), "__")
	return bare
}

func TestReverseRemapRestoresNamespaceDroppedAlias(t *testing.T) {
	body := []byte(`{"model":"claude-opus-4-5","tools":[{"name":"write","input_schema":{"type":"object"}},{"name":"edit","input_schema":{"type":"object"}},{"name":"mcp__file_system__read_file","input_schema":{"type":"object"}}],"messages":[{"role":"user","content":"hi"}]}`)
	_, reverseMap := remapOAuthToolNames(body)
	writeAlias := aliasForOriginal(t, reverseMap, "write")
	bare := bareAlias(writeAlias)

	cases := map[string]string{
		bare:                          "write", // namespace dropped
		"mcp__other_words__" + bare:   "write", // foreign or stale server
		writeAlias:                    "write", // canonical alias
		"write":                       "write", // real name passes through
		"mcp__file_system__read_file": "mcp__file_system__read_file",
		"some_unknown_tool":           "some_unknown_tool", // still passes through
	}
	for emitted, want := range cases {
		resp := []byte(`{"content":[{"type":"tool_use","id":"t1","name":"` + emitted + `","input":{}}]}`)
		restored, err := reverseRemapOAuthToolNames(resp, reverseMap)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", emitted, err)
		}
		if got := ojson.GetBytes(restored, "content.0.name").String(); got != want {
			t.Errorf("emitted %q restored to %q, want %q", emitted, got, want)
		}

		line := []byte(`data: {"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"t1","name":"` + emitted + `","input":{}}}`)
		restoredLine, err := reverseRemapOAuthToolNamesFromStreamLine(line, reverseMap)
		if err != nil {
			t.Fatalf("%s: stream error %v", emitted, err)
		}
		if !strings.Contains(string(restoredLine), `"name":"`+want+`"`) {
			t.Errorf("stream: emitted %q restored line %s, want name %q", emitted, restoredLine, want)
		}
	}
}

func TestNamespaceDroppedNeverShadowsDeclaredTool(t *testing.T) {
	body := []byte(`{"model":"claude-opus-4-5","tools":[{"name":"write","input_schema":{"type":"object"}}],"messages":[{"role":"user","content":"hi"}]}`)
	_, reverseMap := remapOAuthToolNames(body)
	bare := bareAlias(aliasForOriginal(t, reverseMap, "write"))

	// A client that declares the bare alias as its own tool keeps it.
	body2 := []byte(`{"model":"claude-opus-4-5","tools":[{"name":"write","input_schema":{"type":"object"}},{"name":"` + bare + `","input_schema":{"type":"object"}}],"messages":[{"role":"user","content":"hi"}]}`)
	_, reverseMap2 := remapOAuthToolNames(body2)
	resp := []byte(`{"content":[{"type":"tool_use","id":"t1","name":"` + bare + `","input":{}}]}`)
	restored, err := reverseRemapOAuthToolNames(resp, reverseMap2)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got := ojson.GetBytes(restored, "content.0.name").String(); got != bare {
		t.Fatalf("declared tool %q was rewritten to %q", bare, got)
	}
}

func TestNamespaceDroppedAmbiguousPassesThrough(t *testing.T) {
	resolver := newClaudeMCPAliasResolver(map[string]string{
		"mcp__able_baby__fox_write":  "write",
		"mcp__able_baby2__fox_write": "fs_write",
	})
	got, ok, err := resolver.resolveNamespaceDropped("fox_write")
	if err != nil || ok || got != "" {
		t.Fatalf("ambiguous bare alias resolved to (%q, %v, %v), want unchanged pass-through", got, ok, err)
	}
}

func TestNamespaceDroppedSameOriginalTwiceIsUnique(t *testing.T) {
	resolver := newClaudeMCPAliasResolver(map[string]string{
		"mcp__able_baby__fox_write":   "write",
		"mcp__cable_daisy__fox_write": "write",
	})
	got, ok, err := resolver.resolveNamespaceDropped("fox_write")
	if err != nil || !ok || got != "write" {
		t.Fatalf("got (%q, %v, %v), want (\"write\", true, nil)", got, ok, err)
	}
}
