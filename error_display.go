package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorGray   = "\033[90m"
	colorBold   = "\033[1m"
	colorCyan   = "\033[36m"
)

const errorBoxWidth = 60

// maxReasonChars caps the rendered error message. Dynamic-language errors
// routinely embed whole inspected values — a selfupdate failure once dumped
// a multi-megabyte char list into a single reason line, drowning the actual
// problem. Everything past the cap is summarized, not lost silently.
const maxReasonChars = 1200

// maxStackFrames caps the rendered trace depth; consecutive same-name frames
// (recursion) are collapsed first, so deep-but-repetitive traces stay tiny.
const maxStackFrames = 12

// ErrorDisplayConfig controls how errors are displayed
type ErrorDisplayConfig struct {
	Writer         io.Writer
	UseColor       bool
	ShowContext    bool
	ContextLines   int
	ShowStackTrace bool
}

// DefaultErrorConfig returns a default configuration for error display.
// Color is enabled only when stderr is actually a terminal — redirected
// output (logs, CI, pipes) must stay clean of escape sequences.
func DefaultErrorConfig() ErrorDisplayConfig {
	return ErrorDisplayConfig{
		UseColor:       stderrIsTerminal(),
		ShowContext:    true,
		ContextLines:   2,
		ShowStackTrace: true,
	}
}

func stderrIsTerminal() bool {
	fi, err := os.Stderr.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func (c ErrorDisplayConfig) writer() io.Writer {
	if c.Writer != nil {
		return c.Writer
	}
	return os.Stderr
}

func (c ErrorDisplayConfig) colorize(color, text string) string {
	if c.UseColor {
		return color + text + colorReset
	}
	return text
}

// classifyError derives the error-kind badge shown in the box header
// (errors.oak's kind hierarchy: index/key/type/value/math/domain/io/network/
// parse/syntax). An explicit kind always wins; otherwise the reason text is
// classified with a small pattern table — display-only, never load-bearing.
func classifyError(kind, reason string) string {
	if kind != "" {
		return kind
	}
	r := strings.ToLower(reason)
	switch {
	case strings.Contains(r, "unexpected token"),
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
		strings.Contains(r, "is a directory"):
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
		strings.Contains(r, "maximum be"):
		return "domain"
	case strings.Contains(r, "not a function"),
		strings.Contains(r, "cannot be called"),
		strings.Contains(r, "expects"),
		strings.Contains(r, "incompatible"),
		strings.Contains(r, "cannot +"),
		strings.Contains(r, "unsupported"),
		strings.Contains(r, "type"):
		return "type"
	case strings.Contains(r, "key"),
		strings.Contains(r, "no such"):
		return "key"
	}
	return ""
}

// truncateReason caps the reason at maxReasonChars runes and appends an
// explicit summary of what was cut, so giant embedded values degrade to a
// note instead of a wall of text.
func truncateReason(reason string) string {
	runes := []rune(reason)
	if len(runes) <= maxReasonChars {
		return reason
	}
	return string(runes[:maxReasonChars]) +
		fmt.Sprintf("\n… (+%d chars truncated — the message embedded a large value)", len(runes)-maxReasonChars)
}

// renderReason indents continuation lines so multi-line reasons stay inside
// the box, instead of breaking its left edge.
func renderReason(config ErrorDisplayConfig, reason string) string {
	return config.colorize(colorRed, strings.ReplaceAll(truncateReason(reason), "\n", "\n│   "))
}

// loadContextSource fetches the source text for context rendering:
// real files from disk, '(lib:NAME)' synthetic names from the snapshot (a
// selfupdated binary serves updated sources) or the embedded stdlib
// registry, and nothing for other synthetic names.
func loadContextSource(fileName string) ([]byte, bool) {
	if strings.HasPrefix(fileName, "(") {
		if !strings.HasPrefix(fileName, "(lib:") || !strings.HasSuffix(fileName, ")") {
			return nil, false
		}
		name := fileName[5 : len(fileName)-1]
		if data, ok := snapshotLibSource(name); ok {
			return data, true
		}
		if src, ok := allStdlibSources()[name]; ok {
			return []byte(src), true
		}
		return nil, false
	}
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, false
	}
	return data, true
}

// DisplayError formats and displays an error with enhanced formatting
func DisplayError(err error, config ErrorDisplayConfig) {
	if err == nil {
		return
	}

	switch e := err.(type) {
	case parseError:
		displayErrorBox(config, "Parse Error", e.pos.fileName, e.pos, e.reason, nil, "")
	case *runtimeError:
		displayErrorBox(config, "Runtime Error", e.pos.fileName, e.pos, e.reason, e.stackTrace, e.kind)
	default:
		fmt.Fprintf(config.writer(), "%s\n", config.colorize(colorRed, err.Error()))
	}
}

// displayErrorBox renders the full error box. kind is the title ("Parse
// Error"/"Runtime Error"); errorKind is the typed-error kind when known
// ("" = classify from the reason).
func displayErrorBox(config ErrorDisplayConfig, kind, fileName string, p pos, reason string, stackTrace []stackEntry, errorKind string) {
	w := config.writer()

	// Header with fixed width; the kind badge is part of the counted text so
	// header and footer always align.
	label := kind
	if badge := classifyError(errorKind, reason); badge != "" {
		label += " [" + badge + "]"
	}
	dashCount := max(3, errorBoxWidth-4-len([]rune(label)))
	header := "╭─ " + label + " " + strings.Repeat("─", dashCount)
	fmt.Fprintf(w, "\n%s\n", config.colorize(colorBold+colorRed, header))
	fmt.Fprintf(w, "│\n")

	// Position information
	if fileName != "" {
		fmt.Fprintf(w, "│ %s %s\n",
			config.colorize(colorCyan, "File:"),
			config.colorize(colorBold, fileName))
	}
	posLabel := p.String()
	if p.line < 1 && fileName != "" {
		posLabel = "EOF"
	}
	fmt.Fprintf(w, "│ %s %s\n",
		config.colorize(colorCyan, "Position:"),
		config.colorize(colorBold, posLabel))
	fmt.Fprintf(w, "│\n")

	// Error message
	fmt.Fprintf(w, "│ %s\n", renderReason(config, reason))

	// Source context
	if config.ShowContext && fileName != "" {
		displaySourceContext(w, fileName, p.line, p.col, config)
	}

	// Stack trace
	if config.ShowStackTrace && len(stackTrace) > 0 {
		renderStackTrace(w, config, stackTrace)
	}

	// Footer
	fmt.Fprintf(w, "╰%s\n\n", strings.Repeat("─", errorBoxWidth-1))
}

// renderStackTrace prints the trace with recursion collapsed (consecutive
// same-name frames become one "×N" line) and depth capped with an explicit
// elision note, so runaway recursion prints a dozen lines, not thousands.
func renderStackTrace(w io.Writer, config ErrorDisplayConfig, stackTrace []stackEntry) {
	fmt.Fprintf(w, "│\n")
	fmt.Fprintf(w, "│ %s\n", config.colorize(colorYellow, "Stack Trace:"))

	collapsed := make([]stackEntry, 0, len(stackTrace))
	counts := make([]int, 0, len(stackTrace))
	for _, entry := range stackTrace {
		if len(collapsed) > 0 && collapsed[len(collapsed)-1].name == entry.name {
			counts[len(counts)-1]++
			continue
		}
		collapsed = append(collapsed, entry)
		counts = append(counts, 1)
	}

	shown := 0
	for i, entry := range collapsed {
		if shown >= maxStackFrames {
			remaining := len(collapsed) - shown
			fmt.Fprintf(w, "│   %s\n", config.colorize(colorGray,
				fmt.Sprintf("… %d deeper frames elided (run with a larger stack or fix the recursion)", remaining)))
			return
		}
		line := entry.String()
		if counts[i] > 1 {
			line += fmt.Sprintf(" ×%d", counts[i])
		}
		fmt.Fprintf(w, "│   %s\n", config.colorize(colorGray, line))
		shown++
	}
}

func displaySourceContext(w io.Writer, fileName string, line, col int, config ErrorDisplayConfig) {
	content, ok := loadContextSource(fileName)
	if !ok {
		return
	}

	lines := strings.Split(string(content), "\n")
	if line < 1 {
		// EOF-position errors (unterminated source): point at the last
		// non-empty line, which is where the parser ran out of input.
		line = len(lines)
		col = 0
		for line > 1 && strings.TrimSpace(lines[line-1]) == "" {
			line--
		}
	}
	if line > len(lines) {
		return
	}

	fmt.Fprintf(w, "│\n")
	fmt.Fprintf(w, "│ %s\n", config.colorize(colorCyan, "Context:"))

	startLine := max(1, line-config.ContextLines)
	endLine := min(len(lines), line+config.ContextLines)

	for i := startLine; i <= endLine; i++ {
		lineNum := fmt.Sprintf("%4d", i)

		if i == line {
			fmt.Fprintf(w, "│ %s │ %s\n",
				config.colorize(colorRed+colorBold, lineNum),
				config.colorize(colorRed, lines[i-1]))

			// Show error pointer, preserving tab alignment; rune-based so
			// multi-byte characters before the column don't shift the caret.
			if col == 0 && i == line {
				col = len([]rune(lines[i-1])) + 1
			}
			if col > 0 {
				srcRunes := []rune(lines[i-1])
				prefixLen := min(col-1, len(srcRunes))
				pointer := strings.Map(func(r rune) rune {
					if r == '\t' {
						return '\t'
					}
					return ' '
				}, string(srcRunes[:prefixLen])) + "^"
				fmt.Fprintf(w, "│      │ %s\n", config.colorize(colorRed+colorBold, pointer))
			}
		} else {
			fmt.Fprintf(w, "│ %s │ %s\n",
				config.colorize(colorGray, lineNum),
				lines[i-1])
		}
	}
}

// FormatError returns a formatted error string (without printing)
func FormatError(err error) string {
	if err == nil {
		return ""
	}

	switch e := err.(type) {
	case parseError:
		result := fmt.Sprintf("Parse Error at %s", e.pos.String())
		if e.pos.fileName != "" {
			result = fmt.Sprintf("Parse Error in %s at %s", e.pos.fileName, e.pos.String())
		}
		return result + ": " + truncateReason(e.reason)
	case *runtimeError:
		result := fmt.Sprintf("Runtime Error at %s", e.pos.String())
		if e.pos.fileName != "" {
			result = fmt.Sprintf("Runtime Error in %s at %s", e.pos.fileName, e.pos.String())
		}
		result += ": " + truncateReason(e.reason)

		if len(e.stackTrace) > 0 {
			trace := make([]string, len(e.stackTrace))
			for i, entry := range e.stackTrace {
				trace[i] = entry.String()
			}
			result += "\n" + strings.Join(trace, "\n")
		}
		return result
	default:
		return err.Error()
	}
}
