package main

import (
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spcfork/magnolia/internal/readline"
)

const PackFileMagicBytes = "oak \x19\x98\x10\x15"

// runHintsEnabled gates the best-effort diagnostic pass before a source file
// runs. Some findings are guidance rather than safe automatic replacements.
// Disabled globally with --no-hints.
var runHintsEnabled = true

// Full token diagnostics and repeated-pattern analysis can be very expensive
// on large files. The explicit hints command remains available for those.
const maxAutomaticHintsBytes int64 = 64 * 1024

// Command sources are the FILESYSTEM, not this file: cmd/*.oak is embedded
// wholesale and the cliCommands map is derived at init by walking it (the
// file stem is the command name). Adding a command means adding a file
// under cmd/ -- no Go edits.
//
//go:embed cmd/*.oak
var cmdFS embed.FS

var cliCommands = buildCliCommands()

func buildCliCommands() map[string]string {
	m := make(map[string]string)
	entries, err := cmdFS.ReadDir("cmd")
	if err != nil {
		panic(fmt.Sprintf("command registry: reading embedded cmd/: %v", err))
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".oak") {
			continue
		}
		data, rerr := cmdFS.ReadFile("cmd/" + name)
		if rerr != nil {
			panic(fmt.Sprintf("command registry: %v", rerr))
		}
		m[strings.TrimSuffix(name, ".oak")] = string(data)
	}
	return m
}

func isStdinReadable() bool {
	stdin, _ := os.Stdin.Stat()
	return (stdin.Mode() & os.ModeCharDevice) == 0
}

func performCommandIfExists(command string) bool {
	switch command {
	case "repl":
		runRepl()
		return true
	case "eval":
		runEval()
		return true
	case "pipe":
		runPipe()
		return true
	case "profile":
		runProfile()
		return true
	}

	// self-snapshot first: an updated binary serves patched command sources
	// (parse-gated at write time by tools/selfupdate.oak) without Go.
	var commandProgram string
	cmdBytes, snapped := snapshotCmdSource(command)
	if snapped {
		commandProgram = string(cmdBytes)
	} else {
		var ok bool
		commandProgram, ok = cliCommands[command]
		if !ok {
			return false
		}
	}

	ctx := NewContextWithCwd()
	defer ctx.Wait()
	ctx.LoadBuiltins()
	ctx.currentFile = "(" + command + ")"

	if _, err := ctx.Eval(strings.NewReader(commandProgram)); err != nil {
		config := DefaultErrorConfig()
		config.ShowContext = false
		DisplayError(err, config)
		os.Exit(1)
	}

	return true
}

func runPackFile() bool {
	exeFilePath, err := os.Executable()
	if err != nil {
		// NOTE: os.Executable() isn't perfect, and fails in some less than
		// ideal conditions (on certain operating systems, for example). So if
		// we can't find an executable path we just bail.
		return false
	}

	exeFile, err := os.Open(exeFilePath)
	if err != nil {
		return false
	}
	defer exeFile.Close()

	info, err := exeFile.Stat()
	if err != nil {
		return false
	}

	exeFileSize := info.Size()
	// A VFS-bearing pack places a bounded MessagePack file map after the Oak
	// bundle marker. Recover the bundle boundary before applying the legacy
	// bundle reader; an executable without a VFS remains byte-for-byte valid.
	bundleEnd, vfsFiles, err := readPackedVFSTrailer(exeFile, exeFileSize)
	if err != nil {
		fmt.Printf("Invalid packed VFS: %s\n", err)
		os.Exit(1)
	}
	if bundleEnd < 32 {
		return false
	}
	// 24 bundle size bytes, 8 magic bytes. See: cmd/pack.oak
	readFrom := bundleEnd - 24 - 8
	endOfFileBytes := make([]byte, 24+8)
	_, err = exeFile.ReadAt(endOfFileBytes, readFrom)
	if err != nil {
		return false
	}
	if !bytes.Equal(endOfFileBytes[24:], []byte(PackFileMagicBytes)) {
		return false
	}

	bundleSizeString := bytes.TrimLeft(endOfFileBytes[0:24], " ")
	bundleSize, err := strconv.ParseInt(string(bundleSizeString), 10, 64)
	if err != nil {
		// invalid bundle size
		return false
	}
	if bundleSize > readFrom {
		// bundle size too large
		return false
	}

	readBundleFrom := readFrom - bundleSize
	bundleBytes := make([]byte, bundleSize)
	_, err = exeFile.ReadAt(bundleBytes, readBundleFrom)
	if err != nil {
		return false
	}

	ctx := NewContextWithCwd()
	defer ctx.Wait()
	ctx.LoadBuiltins()
	if vfsFiles != nil {
		// runtime-native.oak's ___packed_vfs() reads this global. Only a
		// bounded, read-only file map crosses from the trailer into Oak.
		ctx.scope.put("__Oak_VFS", packedVFSValue(vfsFiles))
		if handled, entryErr := runPackedSourceEntry(&ctx, vfsFiles); handled {
			if entryErr != nil {
				fmt.Println(entryErr)
				os.Exit(1)
			}
			return true
		}
	}

	// workers spawned by a packed bundle re-run the bundle itself
	ctx.eng.entryFile = os.Args[0]
	ctx.eng.entrySource = bundleBytes
	ctx.eng.entryDone = make(chan struct{})
	_, err = ctx.Eval(bytes.NewReader(bundleBytes))
	ctx.eng.markEntryDone()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	return true
}

// printRunHints evaluates the embedded hints engine against a .oak file and
// prints findings and suggested replacements or guidance. Best-effort: any
// engine error is swallowed so the real run is never blocked by the hint pass.
func printRunHints(absFilePath string) {
	if !runHintsEnabled {
		return
	}
	if info, err := os.Stat(absFilePath); err == nil && info.Size() > maxAutomaticHintsBytes {
		fmt.Fprintf(os.Stderr, "[hints] %s: automatic scan skipped (file exceeds %d bytes); use magnolia hints for a full scan\n", absFilePath, maxAutomaticHintsBytes)
		return
	}
	ctx := NewContext(filepath.Dir(absFilePath))
	defer ctx.Wait()
	ctx.LoadBuiltins()
	// Route this context's diagnostics to stderr without changing the
	// process-wide stdout handle used by other contexts or goroutines.
	ctx.SetPrintHook(func(b []byte) int {
		n, _ := os.Stderr.Write(b)
		return n
	})
	// Oak string literal: backslashes first, then quotes.
	lit := strings.ReplaceAll(absFilePath, "\\", "\\\\")
	lit = strings.ReplaceAll(lit, "'", "\\'")
	snippet := "h := import('hints')\n" +
		"{\n\teach: each\n\tlen: len\n} := import('std')\n" +
		"{\n\tsplit: split\n} := import('str')\n" +
		"r := h.checkFile('" + lit + "', false, true)\n" +
		"if r.ok {\n\ttrue -> if len(r.hints) > 0 {\n\t\ttrue -> r.hints |> with each() fn(x) {\n" +
		"\t\t\trep := split(x.replacement, '\\n')\n" +
		"\t\t\tprint('[hints] " + lit + ":' + string(x.line) + ':' + string(x.col) + ' [' + x.rule + '] ' + x.message + '\\n    => ' + rep.0 + '\\n')\n" +
		"\t\t}\n\t}\n\t_ -> ?\n}\n"
	_, _ = ctx.Eval(strings.NewReader(snippet))
}

func runFile(filePath string) {
	runFileWithMode(filePath, false)
}

func runFileBytecode(filePath string) {
	runFileWithMode(filePath, true)
}

func runFileBinary(filePath string) {
	absFilePath, err := filepath.Abs(filePath)
	if err != nil {
		fmt.Printf("Could not resolve %s: %s\n", filePath, err)
		os.Exit(1)
	}

	data, err := os.ReadFile(absFilePath)
	if err != nil {
		fmt.Printf("Could not read %s: %s\n", filePath, err)
		os.Exit(1)
	}

	chunk, err := loadBytecodeChunk(data)
	if err != nil {
		fmt.Printf("Could not load %s: %s\n", filePath, err)
		os.Exit(1)
	}

	ctx := NewContextWithCwd()
	ctx.currentFile = absFilePath
	defer ctx.Wait()
	ctx.LoadBuiltins()

	if _, err = ctx.EvalBytecodeChunk(chunk); err != nil {
		DisplayError(err, DefaultErrorConfig())
		os.Exit(1)
	}
}

// backfillErrorFile attaches the known run target to errors whose position
// lost the file name (EOF/unterminated-source parse errors carry zero pos),
// so the box shows File: and can render source context.
func backfillErrorFile(err error, fileName string) error {
	switch e := err.(type) {
	case parseError:
		if e.pos.fileName == "" {
			e.pos.fileName = fileName
		}
		return e
	case *runtimeError:
		if e.pos.fileName == "" {
			e.pos.fileName = fileName
		}
		return e
	}
	return err
}

func runFileWithMode(filePath string, bytecodeMode bool) {
	absFilePath, err := filepath.Abs(filePath)
	if err != nil {
		fmt.Printf("Could not resolve %s: %s\n", filePath, err)
		os.Exit(1)
	}

	file, err := os.Open(absFilePath)
	if err != nil {
		fmt.Printf("Could not open %s: %s\n", filePath, err)
		os.Exit(1)
	}
	defer file.Close()

	ctx := NewContext(filepath.Dir(absFilePath))
	ctx.currentFile = absFilePath
	ctx.eng.entryFile = absFilePath
	ctx.eng.entryDone = make(chan struct{})
	defer ctx.Wait()
	ctx.LoadBuiltins()
	defer ctx.eng.markEntryDone()

	printRunHints(absFilePath)
	if bytecodeMode {
		_, err = ctx.EvalBytecode(file)
		ctx.eng.markEntryDone()
		if err != nil {
			DisplayError(backfillErrorFile(err, absFilePath), DefaultErrorConfig())
			os.Exit(1)
		}
	} else {
		_, err = ctx.Eval(file)
		ctx.eng.markEntryDone()
		if err != nil {
			DisplayError(backfillErrorFile(err, absFilePath), DefaultErrorConfig())
			os.Exit(1)
		}
	}
}

func runStdin() {
	ctx := NewContextWithCwd()
	ctx.currentFile = "(stdin)"
	defer ctx.Wait()
	ctx.LoadBuiltins()

	if _, err := ctx.Eval(os.Stdin); err != nil {
		DisplayError(backfillErrorFile(err, "(stdin)"), DefaultErrorConfig())
		os.Exit(1)
	}
}

func runRepl() {
	var historyFilePath string
	homeDir, err := os.UserHomeDir()
	if err == nil {
		historyFilePath = filepath.Join(homeDir, ".oak_history")
	}

	rl, err := readline.NewEx(&readline.Config{
		Prompt:      "> ",
		HistoryFile: historyFilePath,
	})
	if err != nil {
		fmt.Println("Could not open the repl")
		os.Exit(1)
	}
	defer rl.Close()

	ctx := NewContextWithCwd()
	ctx.LoadBuiltins()
	ctx.mustLoadAllLibs()

	for {
		line, err := rl.Readline()
		if err != nil { // io.EOF
			break
		}

		// if no input, don't print the null output
		if strings.TrimSpace(line) == "" {
			continue
		}

		ctx.currentFile = "(repl)"
		val, err := ctx.Eval(strings.NewReader(line))
		if err != nil {
			config := DefaultErrorConfig()
			config.ShowContext = false // Don't show context for REPL
			DisplayError(err, config)
			continue
		}
		fmt.Println(val)

		// keep last evaluated result as __ in REPL
		ctx.scope.put("__", val)
	}
}

func runEval() {
	ctx := NewContextWithCwd()
	defer ctx.Wait()
	ctx.LoadBuiltins()
	ctx.mustLoadAllLibs()

	if isStdinReadable() {
		allInput, _ := io.ReadAll(os.Stdin)
		allInputValue := StringValue(allInput)
		ctx.scope.put("stdin", &allInputValue)
	}

	ctx.currentFile = "(eval)"
	prog := strings.Join(os.Args[2:], " ")
	if val, err := ctx.Eval(strings.NewReader(prog)); err == nil {
		if stringVal, ok := val.(*StringValue); ok {
			fmt.Println(string(*stringVal))
		} else {
			fmt.Println(val)
		}
	} else {
		config := DefaultErrorConfig()
		config.ShowContext = false
		DisplayError(err, config)
		os.Exit(1)
	}
}

func runPipe() {
	if !isStdinReadable() {
		return
	}

	ctx := NewContextWithCwd()
	defer ctx.Wait()
	ctx.LoadBuiltins()
	ctx.mustLoadAllLibs()

	rootScope := ctx.scope
	stdin := bufio.NewReader(os.Stdin)
	prog := strings.Join(os.Args[2:], " ")
	for i := 0; ; i++ {
		line, err := stdin.ReadBytes('\n')
		if err == io.EOF {
			break
		} else if err != nil {
			fmt.Println("Could not read piped input")
			os.Exit(1)
		}

		line = bytes.TrimSuffix(line, []byte{'\n'})
		lineValue := StringValue(line)
		// each line gets its own top-level subscope to avoid collisions
		ctx.subScope(&rootScope)
		ctx.scope.put("line", &lineValue)
		ctx.scope.put("i", IntValue(i))

		// NOTE: currently, the same program is re-tokenized and re-parsed on
		// every line. This is not efficient, and can be optimized in the
		// future by parsing once and reusing a single AST.
		outValue, err := ctx.Eval(strings.NewReader(prog))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		var outLine []byte
		switch v := outValue.(type) {
		case NullValue:
			// lines that return ? are filtered out entirely, which lets Oak's
			// shorthand `if pattern -> action` notation become very useful
			continue
		case *StringValue:
			outLine = []byte(*v)
		default:
			outLine = []byte(outValue.String())
		}
		if _, err := os.Stdout.Write(append(outLine, '\n')); err != nil {
			fmt.Println("Could not write piped output")
			os.Exit(1)
		}
	}
}
