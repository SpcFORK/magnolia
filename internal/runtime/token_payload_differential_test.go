package runtime

import (
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"unicode"
)

// Reference implementation of the original identifier and numeral token paths.
// All other token paths continue to use the common implementation. Compare
// positions and consumed input as well as payloads, including malformed input.
func legacyPayloadToken(t *tokenizer) token {
	switch t.peek() {
	case ',', '.', '(', ')', '[', ']', '{', '}', ':', '<', '?', '!', '+', '-', '*', '/', '%', '~', '^', '&', '|', '>', '=', '\'':
		return t.nextToken()
	}
	c := t.next()
	position := t.currentPos()
	if c >= '0' && c <= '9' {
		start := t.index
		sawDot := false
		for !t.isEOF() {
			ch := t.next()
			if unicode.IsDigit(ch) {
			} else if ch == '.' && !sawDot {
				if !t.isEOF() && unicode.IsDigit(t.peek()) {
					sawDot = true
				} else {
					t.back()
					break
				}
			} else if ch == 'e' || ch == 'E' {
				if !t.isEOF() && (t.peek() == '+' || t.peek() == '-') {
					t.next()
				}
				for !t.isEOF() && unicode.IsDigit(t.peek()) {
					t.next()
				}
			} else {
				t.back()
				break
			}
		}
		payload := string(c) + string(t.source[start:t.index])
		if c == '0' && !t.isEOF() {
			base := 0
			switch t.peek() {
			case 'x', 'X':
				base = 16
			case 'b', 'B':
				base = 2
			}
			if base != 0 {
				prefix := t.next()
				start := t.index
				for !t.isEOF() && isValidNumeralBaseDigit(t.peek(), base) {
					t.next()
				}
				payload = "0" + string(prefix) + string(t.source[start:t.index])
			}
		}
		return token{kind: numberLiteral, pos: position, payload: payload}
	}
	start := t.index
	for !t.isEOF() {
		ch := t.peek()
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' || ch == '?' || ch == '!' {
			t.next()
		} else {
			break
		}
	}
	payload := string(c) + string(t.source[start:t.index])
	kind := identifier
	switch payload {
	case "_":
		kind = underscore
	case "if":
		kind = ifKeyword
	case "fn":
		kind = fnKeyword
	case "mc":
		kind = mcKeyword
	case "with":
		kind = withKeyword
	case "cs":
		kind = csKeyword
	case "true":
		kind = trueLiteral
	case "false":
		kind = falseLiteral
	}
	if kind != identifier {
		payload = ""
	}
	return token{kind: kind, pos: position, payload: payload}
}

func TestTokenPayloadDifferential(t *testing.T) {
	check := func(label, source string) {
		t.Helper()
		old, current := newTokenizer(source, label), newTokenizer(source, label)
		for !old.isEOF() {
			if current.isEOF() {
				t.Fatalf("%s: current ended early at %d", label, old.index)
			}
			want, got := legacyPayloadToken(&old), current.nextToken()
			if !reflect.DeepEqual(want, got) || old.index != current.index || old.line != current.line || old.col != current.col {
				t.Fatalf("%s at rune %d: old=%#v (%d:%d) new=%#v (%d:%d)", label, old.index, want, old.line, old.col, got, current.line, current.col)
			}
		}
		if !current.isEOF() {
			t.Fatalf("%s: trailing input at %d", label, current.index)
		}
	}
	for _, text := range []string{"", "0e+x1 0E-b10 0x 0b 123. 1e+", "日本語 café !a a? if iffy", "\xff\x00\xfe", "#!\n// hello\n'a\\'b'"} {
		check("edge", text)
	}
	rng := rand.New(rand.NewSource(483701))
	alphabet := []byte("abcXYZ019._?!eExXbB+-*/()[]{} \n\t\r'\\\xff\x80\xc3\xa9")
	for i := 0; i < 1000; i++ {
		bytes := make([]byte, rng.Intn(120))
		for j := range bytes {
			bytes[j] = alphabet[rng.Intn(len(alphabet))]
		}
		check("random", string(bytes))
	}
	files, err := filepath.Glob("lib/*.oak")
	if err != nil || len(files) == 0 {
		t.Fatalf("library corpus unavailable: %v", err)
	}
	for _, path := range files {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		check(path, string(source))
	}
}
