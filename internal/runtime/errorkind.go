package runtime

import "strings"

// classifyReason derives the typed-error kind (the lib/errors.oak hierarchy:
// index/key/type/value/math/domain/io/network/parse/syntax) from an error
// message. Display-only heuristics — never load-bearing for control flow —
// but they let errors.is() classify engine errors without touching hundreds
// of construction sites. The display classifier and the error-value kind
// field both route through here.
func classifyReason(reason string) string {
	r := strings.ToLower(reason)
	switch {
	case strings.Contains(r, "unexpected token"),
		strings.Contains(r, "parse error"),
		strings.Contains(r, "parse error"),
		strings.Contains(r, "unexpected end of input"),
		strings.Contains(r, "expected comma"),
		strings.Contains(r, "expected leftbrace"),
		strings.Contains(r, "expected _"):
		return "parse"
	case strings.Contains(r, "could not open"),
		strings.Contains(r, "no such file"),
		strings.Contains(r, "permission denied"),
		strings.Contains(r, "failed to write"),
		strings.Contains(r, "is a directory"),
		strings.Contains(r, "failed to rename"),
		strings.Contains(r, "connection"):
		return "io"
	case strings.Contains(r, "out of bounds"),
		strings.Contains(r, "out of range"),
		strings.Contains(r, "index"):
		return "index"
	case strings.Contains(r, "division"),
		strings.Contains(r, "modulo"),
		strings.Contains(r, "nan"):
		return "math"
	case strings.Contains(r, "budget exceeded"),
		strings.Contains(r, "recursion"),
		strings.Contains(r, "mailbox overflow"),
		strings.Contains(r, "maximum be"),
		strings.Contains(r, "timeout"):
		return "domain"
	case strings.Contains(r, "not a function"),
		strings.Contains(r, "cannot be called"),
		strings.Contains(r, "expects"),
		strings.Contains(r, "incompatible"),
		strings.Contains(r, "cannot +"),
		strings.Contains(r, "unsupported"),
		strings.Contains(r, "type"),
		strings.Contains(r, "expected string"),
		strings.Contains(r, "expected int"),
		strings.Contains(r, "expected list"),
		strings.Contains(r, "expected object"):
		return "type"
	case strings.Contains(r, "key"),
		strings.Contains(r, "no such"):
		return "key"
	}
	return ""
}
