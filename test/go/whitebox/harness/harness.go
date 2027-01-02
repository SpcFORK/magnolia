// Package harness runs the runtime's white-box tests using the real runtime
// source and test files stored separately from production code.
package harness

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Root finds the checkout from the current working directory.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("repository root not found")
		}
		dir = parent
	}
}

// Packages lists the production packages with separately stored white-box tests.
func Packages() []string {
	return []string{
		"internal/runtime", "cmd/install", "installer/bootstrap", "internal/nativecall",
		"internal/readline", "internal/userpath", "internal/wasm", "internal/websocket",
	}
}

// Run invokes the runtime white-box suite using ordinary go test flags.
func Run(args []string, stdout, stderr io.Writer) error {
	return RunPackage("internal/runtime", args, stdout, stderr)
}

// RunPackage invokes go test on a production package with its original
// white-box test sources overlaid into it. Arguments are ordinary go test flags.
func RunPackage(pkg string, args []string, stdout, stderr io.Writer) error {
	known := false
	for _, candidate := range Packages() {
		if candidate == pkg {
			known = true
			break
		}
	}
	if !known {
		return fmt.Errorf("unknown white-box test package %q", pkg)
	}
	root, err := Root()
	if err != nil {
		return err
	}
	source := filepath.Join(root, "test", "go", "packages", "_whitebox", filepath.FromSlash(pkg))
	if pkg == "internal/runtime" {
		source = filepath.Join(root, "test", "go", "runtime", "_whitebox")
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	replacements := make(map[string]string)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		destination := filepath.Join(root, filepath.FromSlash(pkg), entry.Name())
		if _, err := os.Lstat(destination); err == nil {
			return fmt.Errorf("test also exists in production directory: %s", destination)
		} else if !os.IsNotExist(err) {
			return err
		}
		replacements[destination] = filepath.Join(source, entry.Name())
	}
	if len(replacements) == 0 {
		return fmt.Errorf("no test files found in %s", source)
	}
	data, err := json.Marshal(struct{ Replace map[string]string }{Replace: replacements})
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "magnolia-runtime-tests-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	overlay := filepath.Join(dir, "overlay.json")
	if err = os.WriteFile(overlay, data, 0600); err != nil {
		return err
	}
	// Go requires package arguments before -args; preserve any test-binary
	// arguments following it rather than treating them as packages.
	before, after := args, []string(nil)
	for i, arg := range args {
		if arg == "-args" {
			before, after = args[:i], args[i:]
			break
		}
	}
	goArgs := append([]string{"test", "-overlay", overlay}, before...)
	goArgs = append(goArgs, "./"+pkg)
	goArgs = append(goArgs, after...)
	cmd := exec.Command("go", goArgs...)
	cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.Stdin = root, stdout, stderr, os.Stdin
	return cmd.Run()
}
