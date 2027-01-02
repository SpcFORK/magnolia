package runtime

import "fmt"

// persistedMacroMayBeUsed is deliberately conservative: any identifier matching
// a prior macro can denote a call after parser sugar such as a pipeline. If
// declaration metadata is unfamiliar, keep the full expansion path.
func persistedMacroMayBeUsed(declarations Value, tokens []token) bool {
	if declarations == nil {
		return false
	}
	list, ok := declarations.(*ListValue)
	if !ok || list == nil {
		return true
	}
	names := make(map[string]struct{}, len(*list))
	for _, declaration := range *list {
		node, ok := declaration.(ObjectValue)
		if !ok || node["type"] != AtomValue("macroDef") {
			return true
		}
		name, ok := node["name"].(*StringValue)
		if !ok || name == nil || name.stringContent() == "" {
			return true
		}
		names[name.stringContent()] = struct{}{}
	}
	for _, tok := range tokens {
		if tok.kind == identifier {
			if _, found := names[tok.payload]; found {
				return true
			}
		}
	}
	return false
}

// Keep this syntactic preflight in sync with build-imports.builtinMacros.
func isBuiltinMacroName(name string) bool {
	switch name {
	case "ast", "fromAst", "comprehend", "foreign", "target_if", "platform_if", "class_fields", "object_chain", "match", "guard", "with_resource", "validate",
		"state_machine", "binary_layout", "let_value", "if_present", "tap_value", "recover_result":
		return true
	default:
		return false
	}
}

// preprocessMacros uses the same Oak expansion pass as the builder. It runs
// only for macro declarations, persisted declarations, or a bare builtin
// macro call, so unrelated programs keep their original positions. Bare built-in
// names are syntactically reserved; property calls and declarations are not.
func (c *Context) preprocessMacros(program string, tokens []token, fileName string) (string, Value, error) {
	found := false
	for i, tok := range tokens {
		isDeclaration := tok.kind == mcKeyword && (i == 0 || tokens[i-1].kind != colon || (i+1 < len(tokens) && tokens[i+1].kind == identifier))
		isBuiltinMacro := tok.kind == identifier && isBuiltinMacroName(tok.payload) && i+1 < len(tokens) && tokens[i+1].kind == leftParen && (i == 0 || (tokens[i-1].kind != dot && tokens[i-1].kind != fnKeyword && tokens[i-1].kind != mcKeyword && tokens[i-1].kind != csKeyword))
		if isDeclaration || isBuiltinMacro {
			found = true
			break
		}
	}
	if !found && !persistedMacroMayBeUsed(c.macroDeclarations, tokens) {
		return program, nil, nil
	}
	lib, err := c.LoadLib("macro-runtime")
	if err != nil {
		return "", nil, err
	}
	obj, ok := lib.(ObjectValue)
	if !ok {
		return "", nil, fmt.Errorf("macro runtime did not return a module")
	}
	previous := c.macroDeclarations
	if previous == nil {
		previous = null
	}
	result, callErr := c.EvalFnValue(obj["expandSource"], false, MakeString(program), MakeString(fileName), previous)
	if callErr != nil {
		return "", nil, callErr
	}
	res, ok := result.(ObjectValue)
	if !ok {
		return "", nil, fmt.Errorf("macro runtime returned an invalid result")
	}
	if res["type"] == AtomValue("error") {
		msg := "macro expansion failed"
		if s, ok := res["error"].(*StringValue); ok {
			msg = s.stringContent()
		}
		p := pos{fileName: fileName}
		if coords, ok := res["pos"].(*ListValue); ok && len(*coords) >= 3 {
			if line, ok := (*coords)[1].(IntValue); ok {
				p.line = int(line)
			}
			if col, ok := (*coords)[2].(IntValue); ok {
				p.col = int(col)
			}
		}
		return "", nil, parseError{reason: msg, pos: p}
	}
	s, ok := res["source"].(*StringValue)
	if !ok {
		return "", nil, fmt.Errorf("macro runtime returned no source")
	}
	declarations := res["declarations"]
	// A built-in-only expansion must not leave an empty persistent macro
	// namespace that forces unrelated later evaluations through the renderer.
	if c.macroDeclarations == nil {
		if list, ok := declarations.(*ListValue); ok && len(*list) == 0 {
			declarations = nil
		}
	}
	return s.stringContent(), declarations, nil
}
