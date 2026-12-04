package helps

import (
	"strings"

	"github.com/MoeForge/moego/json"
	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
)

// antigravityIdentityPrefix marks a system instruction that already comes from an
// Antigravity client, with or without the <identity> tag that current clients use.
// Such requests pass through unchanged.
const antigravityIdentityPrefix = "You are Antigravity"

var antigravitySystemInstructionPaths = []string{"request.systemInstruction", "request.system_instruction"}

// ApplyAntigravityCloakDoc gives requests from other clients the Antigravity
// identity. The upstream rejects third-party agent prompts in the system
// instruction, so the caller's system text moves into a <user_rules> part at the
// start of the first user turn, and the system instruction becomes the cloak
// prompt. Requests without contents (continuations) stay unchanged because they
// have no turn to hold the caller's rules. It reports whether doc changed.
func ApplyAntigravityCloakDoc(doc *ojson.Doc, cloak config.AntigravityCloakConfig) bool {
	if doc == nil || doc.Len() == 0 || !cloak.Enabled() || !doc.Get("request.contents").IsArray() {
		return false
	}
	callerText, role := antigravityCallerSystemInstruction(doc)
	if isAntigravityIdentityPrompt(callerText) {
		return false
	}

	instruction := map[string]any{"parts": []map[string]string{{"text": cloak.ResolvedSystemPrompt()}}}
	if role != "" {
		instruction["role"] = role
	}
	rawInstruction, errMarshal := json.Marshal(instruction)
	if errMarshal != nil {
		return false
	}
	for _, path := range antigravitySystemInstructionPaths {
		if doc.Get(path).Exists() {
			if errDelete := doc.Delete(path); errDelete != nil {
				return false
			}
		}
	}
	if errSet := doc.SetRawBytes("request.systemInstruction", rawInstruction); errSet != nil {
		return false
	}
	if strings.TrimSpace(callerText) != "" {
		prependAntigravityUserText(doc, "<user_rules>\n"+callerText+"\n</user_rules>")
	}
	return true
}

func isAntigravityIdentityPrompt(text string) bool {
	text = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "<identity>"))
	return strings.HasPrefix(text, antigravityIdentityPrefix)
}

// antigravityCallerSystemInstruction returns the caller's system text, with text
// parts joined by newlines, and the instruction's role when it has one.
func antigravityCallerSystemInstruction(doc *ojson.Doc) (text, role string) {
	var texts []string
	for _, path := range antigravitySystemInstructionPaths {
		instruction := doc.Get(path)
		if !instruction.Exists() {
			continue
		}
		if instruction.Type == ojson.String {
			texts = append(texts, instruction.String())
			continue
		}
		if role == "" {
			role = instruction.Get("role").String()
		}
		instruction.Get("parts").ForEach(func(_, part ojson.Result) bool {
			if value := part.Get("text"); value.Type == ojson.String {
				texts = append(texts, value.String())
			}
			return true
		})
	}
	return strings.Join(texts, "\n"), role
}

// prependAntigravityUserText puts text first in the first user turn, or adds a
// new user turn when the conversation starts with another role.
func prependAntigravityUserText(doc *ojson.Doc, text string) {
	rawPart, errMarshal := json.Marshal(map[string]string{"text": text})
	if errMarshal != nil {
		return
	}
	first := doc.Get("request.contents.0")
	if first.Get("role").String() == "user" && first.Get("parts").IsArray() {
		_ = doc.SetRaw("request.contents.0.parts", prependRaw(string(rawPart), first.Get("parts")))
		return
	}
	turn := `{"role":"user","parts":[` + string(rawPart) + `]}`
	_ = doc.SetRaw("request.contents", prependRaw(turn, doc.Get("request.contents")))
}

// prependRaw returns a JSON array with item followed by the elements of array.
func prependRaw(item string, array ojson.Result) string {
	var b strings.Builder
	b.WriteString("[")
	b.WriteString(item)
	array.ForEach(func(_, element ojson.Result) bool {
		b.WriteString(",")
		b.WriteString(element.Raw)
		return true
	})
	b.WriteString("]")
	return b.String()
}
