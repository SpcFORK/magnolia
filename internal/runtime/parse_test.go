package runtime

import (
	"bytes"
	"math/rand"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func tok(kind tokKind, line, col int) *token {
	return &token{kind: kind, pos: pos{line: line, col: col}}
}

func tokv(kind tokKind, payload string, line, col int) token {
	return token{kind: kind, payload: payload, pos: pos{line: line, col: col}}
}

// ---------------------------------------------------------------------------
// Token / position string forms
// ---------------------------------------------------------------------------

func TestPosString(t *testing.T) {
	p := pos{line: 12, col: 34}
	if got := p.String(); got != "[12:34]" {
		t.Fatalf("unexpected pos string: %q", got)
	}
}

func TestTokenString(t *testing.T) {
	tests := []struct {
		name string
		tok  token
		want string
	}{
		{name: "unknown", tok: token{kind: unknown}, want: "(unknown token)"},
		{name: "comment", tok: token{kind: comment, payload: "hello"}, want: "//(hello)"},
		{name: "comma", tok: token{kind: comma}, want: ","},
		{name: "dot", tok: token{kind: dot}, want: "."},
		{name: "left paren", tok: token{kind: leftParen}, want: "("},
		{name: "right paren", tok: token{kind: rightParen}, want: ")"},
		{name: "left bracket", tok: token{kind: leftBracket}, want: "["},
		{name: "right bracket", tok: token{kind: rightBracket}, want: "]"},
		{name: "left brace", tok: token{kind: leftBrace}, want: "{"},
		{name: "right brace", tok: token{kind: rightBrace}, want: "}"},
		{name: "assign", tok: token{kind: assign}, want: ":="},
		{name: "nonlocal assign", tok: token{kind: nonlocalAssign}, want: "<-"},
		{name: "pipe", tok: token{kind: pipeArrow}, want: "|>"},
		{name: "branch", tok: token{kind: branchArrow}, want: "->"},
		{name: "push", tok: token{kind: pushArrow}, want: "<<"},
		{name: "colon", tok: token{kind: colon}, want: ":"},
		{name: "ellipsis", tok: token{kind: ellipsis}, want: "..."},
		{name: "question", tok: token{kind: qmark}, want: "?"},
		{name: "exclam", tok: token{kind: exclam}, want: "!"},
		{name: "tilde", tok: token{kind: tilde}, want: "~"},
		{name: "plus", tok: token{kind: plus}, want: "+"},
		{name: "minus", tok: token{kind: minus}, want: "-"},
		{name: "times", tok: token{kind: times}, want: "*"},
		{name: "divide", tok: token{kind: divide}, want: "/"},
		{name: "modulus", tok: token{kind: modulus}, want: "%"},
		{name: "power", tok: token{kind: power}, want: "**"},
		{name: "xor", tok: token{kind: xor}, want: "^"},
		{name: "and", tok: token{kind: and}, want: "&"},
		{name: "or", tok: token{kind: or}, want: "|"},
		{name: "greater", tok: token{kind: greater}, want: ">"},
		{name: "less", tok: token{kind: less}, want: "<"},
		{name: "eq", tok: token{kind: eq}, want: "="},
		{name: "deep eq", tok: token{kind: deepEq}, want: "=="},
		{name: "geq", tok: token{kind: geq}, want: ">="},
		{name: "leq", tok: token{kind: leq}, want: "<="},
		{name: "neq", tok: token{kind: neq}, want: "!="},
		{name: "rshift", tok: token{kind: rshift}, want: ">>"},
		{name: "if keyword", tok: token{kind: ifKeyword}, want: "if"},
		{name: "fn keyword", tok: token{kind: fnKeyword}, want: "fn"},
		{name: "with keyword", tok: token{kind: withKeyword}, want: "with"},
		{name: "cs keyword", tok: token{kind: csKeyword}, want: "cs"},
		{name: "underscore", tok: token{kind: underscore}, want: "_"},
		{name: "identifier", tok: token{kind: identifier, payload: "name"}, want: "var(name)"},
		{name: "true literal", tok: token{kind: trueLiteral}, want: "true"},
		{name: "string", tok: token{kind: stringLiteral, payload: "a\nb"}, want: "string(\"a\\nb\")"},
		{name: "number", tok: token{kind: numberLiteral, payload: "12.5"}, want: "number(12.5)"},
		{name: "false literal", tok: token{kind: falseLiteral}, want: "false"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.tok.String(); got != tt.want {
				t.Fatalf("unexpected token string: got %q, want %q", got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Tokenizer
// ---------------------------------------------------------------------------

func TestTokenizerPeekAheadEOF(t *testing.T) {
	tk := newTokenizer("ab", "x.oak")
	if got := tk.peekAhead(5); got != ' ' {
		t.Fatalf("expected EOF sentinel whitespace, got %q", got)
	}
}

func TestTokenizerBasePrefixedNumerals(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		payload string
	}{
		{name: "hex", source: "0x3", payload: "0x3"},
		{name: "hex uppercase prefix", source: "0XAf", payload: "0XAf"},
		{name: "binary", source: "0b0011", payload: "0b0011"},
		{name: "binary uppercase prefix", source: "0B11", payload: "0B11"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tk := newTokenizer(tt.source, "x.oak")
			tokens := tk.tokenize()
			if len(tokens) == 0 {
				t.Fatal("expected at least one token")
			}

			if tokens[0].kind != numberLiteral {
				t.Fatalf("expected first token to be numberLiteral, got %v", tokens[0].kind)
			}

			if tokens[0].payload != tt.payload {
				t.Fatalf("unexpected number payload: got %q, want %q", tokens[0].payload, tt.payload)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// AST node string forms
// ---------------------------------------------------------------------------

func TestAstNodeStringHelpers(t *testing.T) {
	baseTok := tok(identifier, 1, 1)

	strNode := stringNode{payload: []byte("hello"), tok: baseTok}
	intN := intNode{payload: 42, tok: baseTok}
	floatN := floatNode{payload: 3.5, tok: baseTok}
	trueN := boolNode{payload: true, tok: baseTok}
	falseN := boolNode{payload: false, tok: baseTok}
	atomN := atomNode{payload: "ok", tok: baseTok}
	identN := identifierNode{payload: "x", tok: baseTok}

	tests := []struct {
		name string
		node astNode
		want string
	}{
		{name: "empty", node: emptyNode{tok: baseTok}, want: "_"},
		{name: "null", node: nullNode{tok: baseTok}, want: "?"},
		{name: "string", node: strNode, want: "\"hello\""},
		{name: "int", node: intN, want: "42"},
		{name: "float", node: floatN, want: "3.5"},
		{name: "bool true", node: trueN, want: "true"},
		{name: "bool false", node: falseN, want: "false"},
		{name: "atom", node: atomN, want: ":ok"},
		{name: "identifier", node: identN, want: "x"},
		{name: "list", node: listNode{elems: []astNode{intN, atomN}, tok: baseTok}, want: "[42, :ok]"},
		{name: "object", node: objectNode{entries: []objectEntry{{key: identN, val: strNode}}, tok: baseTok}, want: "{ x: \"hello\" }"},
		{name: "assignment local", node: assignmentNode{isLocal: true, left: identN, right: intN, tok: baseTok}, want: "x := 42"},
		{name: "assignment nonlocal", node: assignmentNode{isLocal: false, left: identN, right: intN, tok: baseTok}, want: "x <- 42"},
		{name: "property access", node: propertyAccessNode{left: identN, right: identifierNode{payload: "y", tok: baseTok}, tok: baseTok}, want: "(x.y)"},
		{name: "unary", node: unaryNode{op: minus, right: intN, tok: baseTok}, want: "-42"},
		{name: "binary", node: binaryNode{op: plus, left: intN, right: intNode{payload: 1, tok: baseTok}, tok: baseTok}, want: "(42 + 1)"},
		{name: "fn call", node: fnCallNode{fn: identN, args: []astNode{intN}, restArg: atomN, tok: baseTok}, want: "call[x](42, :ok...)"},
		{name: "if expr", node: ifExprNode{cond: identN, branches: []ifBranch{{target: atomN, body: intN}}, tok: baseTok}, want: "if x {:ok -> 42}"},
		{name: "block", node: blockNode{exprs: []astNode{intN, identN}, tok: baseTok}, want: "{ 42, x }"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.node.String(); got != tt.want {
				t.Fatalf("unexpected string form: got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFnAndClassNodeString(t *testing.T) {
	baseTok := tok(identifier, 1, 1)
	body := blockNode{exprs: []astNode{intNode{payload: 1, tok: baseTok}}, tok: baseTok}

	anon := fnNode{args: []string{"a"}, restArg: "rest", body: body, tok: baseTok}
	if got := anon.String(); got != "fn(a, rest...) { 1 }" {
		t.Fatalf("unexpected anonymous fn string: %q", got)
	}

	named := fnNode{name: "sum", args: []string{"x", "y"}, body: body, tok: baseTok}
	if got := named.String(); got != "fn sum(x, y) { 1 }" {
		t.Fatalf("unexpected named fn string: %q", got)
	}

	plainClass := classNode{name: "User", args: []string{"id"}, body: body, tok: baseTok}
	if got := plainClass.String(); got != "cs User(id) { 1 }" {
		t.Fatalf("unexpected class string without parents: %q", got)
	}

	derived := classNode{
		name:        "Admin",
		args:        []string{"id"},
		restArg:     "rest",
		staticExprs: []astNode{identifierNode{payload: "x", tok: baseTok}},
		parents:     []astNode{identifierNode{payload: "Base", tok: baseTok}},
		body:        body,
		tok:         baseTok,
	}
	got := derived.String()
	if !strings.Contains(got, "cs Admin(id, rest...)") {
		t.Fatalf("missing class head in %q", got)
	}
	if !strings.Contains(got, "(Base) -> { 1 }") {
		t.Fatalf("missing inheritance body in %q", got)
	}
}

// ---------------------------------------------------------------------------
// Parser helpers
// ---------------------------------------------------------------------------

func TestParserPeekAheadAndReadUntilTokenKind(t *testing.T) {
	p := newParser([]token{{kind: identifier}, {kind: plus}, {kind: numberLiteral}})

	if got := p.peekAhead(1).kind; got != plus {
		t.Fatalf("expected plus token, got %v", got)
	}
	if got := p.peekAhead(10).kind; got != comma {
		t.Fatalf("expected comma sentinel, got %v", got)
	}

	read := p.readUntilTokenKind(numberLiteral)
	if len(read) != 2 {
		t.Fatalf("expected 2 tokens read, got %d", len(read))
	}
	if p.peek().kind != numberLiteral {
		t.Fatalf("expected parser to stop on delimiter token")
	}
}

func TestParseErrorError(t *testing.T) {
	err := parseError{reason: "bad syntax", pos: pos{line: 4, col: 2}}
	if got := err.Error(); got != "Parse error at [4:2]: bad syntax" {
		t.Fatalf("unexpected parseError.Error output: %q", got)
	}
}

func TestBlockNodePos(t *testing.T) {
	blockTok := tok(leftBrace, 8, 3)
	n := blockNode{tok: blockTok}
	p := n.pos()
	if p.line != 8 || p.col != 3 {
		t.Fatalf("unexpected block position: %+v", p)
	}
}

func TestParserExpect(t *testing.T) {
	p := newParser([]token{{kind: identifier, payload: "x", pos: pos{line: 1, col: 1}}})

	tok, err := p.expect(identifier)
	if err != nil {
		t.Fatalf("expected successful expect, got error: %v", err)
	}
	if tok.kind != identifier {
		t.Fatalf("unexpected token kind: %v", tok.kind)
	}

	p = newParser([]token{{kind: numberLiteral, payload: "1", pos: pos{line: 3, col: 4}}})
	_, err = p.expect(identifier)
	if err == nil {
		t.Fatalf("expected mismatch error")
	}
	if !strings.Contains(err.Error(), "Unexpected token number(1), expected var()") {
		t.Fatalf("unexpected mismatch message: %q", err.Error())
	}

	p = newParser([]token{})
	_, err = p.expect(identifier)
	if err == nil {
		t.Fatalf("expected EOF error")
	}
	if !strings.Contains(err.Error(), "Unexpected end of input") {
		t.Fatalf("unexpected EOF error message: %q", err.Error())
	}
}

func TestParseUnitErrors(t *testing.T) {
	p := newParser([]token{
		tokv(colon, "", 1, 1),
		tokv(comma, "", 1, 2),
	})
	_, err := p.parseUnit()
	if err == nil || !strings.Contains(err.Error(), "Expected identifier after ':'") {
		t.Fatalf("expected atom parse error, got %v", err)
	}

	p = newParser([]token{
		tokv(leftBracket, "", 1, 1),
		tokv(numberLiteral, "1", 1, 2),
		tokv(numberLiteral, "2", 1, 3),
		tokv(rightBracket, "", 1, 4),
	})
	_, err = p.parseUnit()
	if err == nil || !strings.Contains(err.Error(), "expected comma or ]") {
		t.Fatalf("expected list comma error, got %v", err)
	}

	p = newParser([]token{
		tokv(leftBrace, "", 1, 1),
		tokv(identifier, "x", 1, 2),
	})
	_, err = p.parseUnit()
	if err == nil || !strings.Contains(err.Error(), "Unexpected end of input inside block or object") {
		t.Fatalf("expected block/object EOF error, got %v", err)
	}
}

func TestParseUnitBasePrefixedIntLiteral(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    int64
	}{
		{name: "hex", payload: "0x3", want: 3},
		{name: "hex uppercase prefix", payload: "0Xf", want: 15},
		{name: "hex with e digit", payload: "0xe9", want: 233},
		{name: "hex with multiple e digits", payload: "0xabcdef", want: 11259375},
		{name: "binary", payload: "0b0011", want: 3},
		{name: "binary uppercase prefix", payload: "0B11", want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newParser([]token{tokv(numberLiteral, tt.payload, 1, 1)})
			node, err := p.parseUnit()
			if err != nil {
				t.Fatalf("parseUnit returned error: %v", err)
			}

			intLit, ok := node.(intNode)
			if !ok {
				t.Fatalf("expected intNode, got %T", node)
			}

			if intLit.payload != tt.want {
				t.Fatalf("unexpected int value: got %d, want %d", intLit.payload, tt.want)
			}
		})
	}
}

func TestParseNodePipeAndWithErrors(t *testing.T) {
	p := newParser([]token{
		tokv(identifier, "x", 1, 1),
		tokv(pipeArrow, "", 1, 2),
		tokv(identifier, "y", 1, 3),
	})
	_, err := p.parseNode()
	if err == nil || !strings.Contains(err.Error(), "Expected function call after |>") {
		t.Fatalf("expected pipe call error, got %v", err)
	}

	p = newParser([]token{
		tokv(withKeyword, "", 1, 1),
		tokv(identifier, "x", 1, 2),
		tokv(numberLiteral, "1", 1, 3),
	})
	_, err = p.parseNode()
	if err == nil || !strings.Contains(err.Error(), "with keyword should be followed by a function call") {
		t.Fatalf("expected with-call parse error, got %v", err)
	}
}

func TestParseTopLevelMissingComma(t *testing.T) {
	p := newParser([]token{
		tokv(identifier, "x", 1, 1),
		tokv(identifier, "y", 1, 2),
	})
	_, err := p.parse()
	if err == nil || !strings.Contains(err.Error(), "Unexpected token var(y), expected ,") {
		t.Fatalf("expected top-level comma error, got %v", err)
	}
}

// referenceLiteralDecode preserves the original rune-by-rune decoder as an
// independent oracle, including invalid UTF-8 and malformed escape behavior.
func referenceLiteralDecode(payload string) []byte {
	var out bytes.Buffer
	runes := []rune(payload)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c == '\\' {
			if i+1 >= len(runes) {
				break
			}
			i++
			c = runes[i]
			switch c {
			case 't':
				_ = out.WriteByte('\t')
			case 'n':
				_ = out.WriteByte('\n')
			case 'r':
				_ = out.WriteByte('\r')
			case 'f':
				_ = out.WriteByte('\f')
			case 'x':
				if i+2 >= len(runes) {
					_ = out.WriteByte('x')
					continue
				}
				hex, err := strconv.ParseUint(string(runes[i+1])+string(runes[i+2]), 16, 8)
				if err == nil {
					i += 2
					_ = out.WriteByte(byte(hex))
				} else {
					_ = out.WriteByte('x')
				}
			default:
				_, _ = out.WriteRune(c)
			}
		} else {
			_, _ = out.WriteRune(c)
		}
	}
	return out.Bytes()
}

func TestStringLiteralDecoderDifferential(t *testing.T) {
	cases := []string{"", "ascii text", "é😀", "\\", "\\n\\t\\r\\f", "\\x00\\xff", "\\x1", "\\xZZ", string([]byte{0xff, 'a'})}
	random := rand.New(rand.NewSource(59861))
	alphabet := []byte{'a', 'x', '0', 'f', 'n', '\\', '\'', '\n', 0, 0x80, 0xc3, 0xa9, 0xff}
	for i := 0; i < 4096; i++ {
		b := make([]byte, random.Intn(64))
		for j := range b {
			b[j] = alphabet[random.Intn(len(alphabet))]
		}
		cases = append(cases, string(b))
	}
	for _, input := range cases {
		p := newParser([]token{{kind: stringLiteral, payload: input}})
		node, err := p.parseUnit()
		if err != nil {
			t.Fatalf("%q: %v", input, err)
		}
		got := node.(stringNode).payload
		want := referenceLiteralDecode(input)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("input %q: got %x (%v), want %x (%v)", input, got, got == nil, want, want == nil)
		}
	}
	p := newParser([]token{{kind: stringLiteral, payload: "same"}, {kind: stringLiteral, payload: "same"}})
	a, _ := p.parseUnit()
	b, _ := p.parseUnit()
	a.(stringNode).payload[0] = 'X'
	if string(b.(stringNode).payload) != "same" {
		t.Fatal("decoded strings unexpectedly share mutable storage")
	}
}

// The Go parser must accept the production C code generator as well as
// focused syntax fixtures. Keep this as an ordinary test, not an env-driven
// scratch probe that silently skips during CI.
func TestParseCodegenC(t *testing.T) {
	const path = "lib/codegen-c.oak"
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tokenizer := newTokenizer(string(source), path)
	tokens := tokenizer.tokenize()
	parser := newParser(tokens)
	if _, err := parser.parse(); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
}
