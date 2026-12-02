package executor

import (
	"strings"

	log "github.com/sirupsen/logrus"
)

// resolveNamespaceDropped restores an alias whose virtual server component the
// model dropped or replaced: the bare tool component ("crystal_write" for
// "mcp__sail_river__crystal_write") or that component under a foreign server.
//
// Only an exact, unique tool-component match is accepted, and a name that the
// client declared itself always passes through unchanged. An ambiguous match
// also passes through unchanged: the client then reports an unknown tool for
// that single call instead of the whole response failing.
func (resolver claudeMCPAliasResolver) resolveNamespaceDropped(name string) (string, bool, error) {
	if name == "" || len(resolver.aliases) == 0 {
		return "", false, nil
	}
	for _, entry := range resolver.aliases {
		if entry.original == name {
			return "", false, nil
		}
	}
	for _, original := range resolver.passthroughs {
		if original == name {
			return "", false, nil
		}
	}
	toolComponent := name
	if rest, ok := strings.CutPrefix(name, "mcp__"); ok {
		_, tail, found := strings.Cut(rest, "__")
		if !found || tail == "" {
			return "", false, nil
		}
		toolComponent = tail
	}
	matched := make(map[string]struct{}, 1)
	for _, entry := range resolver.aliases {
		if entry.parts.toolID+"_"+entry.parts.semantic == toolComponent {
			matched[entry.original] = struct{}{}
		}
	}
	switch {
	case len(matched) == 1:
		for original := range matched {
			log.Debugf("claude oauth mcp alias: recovered namespace-dropped tool name %q as %q", name, original)
			return original, true, nil
		}
	case len(matched) > 1:
		log.Warnf("claude oauth mcp alias: namespace-dropped tool name %q matches several declared tools; forwarding it unchanged", name)
	}
	return "", false, nil
}
