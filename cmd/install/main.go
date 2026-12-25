// Command install builds Magnolia from this checkout and installs it for the
// current user. It does not download binaries, change PATH, or elevate.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var licenseFiles = []string{
	"LICENSE", "OAK-LICENSE", "internal/readline/LICENSE", "internal/readline/LICENSE-Go",
	"internal/readline/unix/LICENSE", "internal/websocket/LICENSE", "internal/websocket/LICENSE-Go",
}

func defaultBinDir() (string, error) {
	if runtime.GOOS == "windows" {
		if base := os.Getenv("LOCALAPPDATA"); base != "" {
			return filepath.Join(base, "Magnolia", "bin"), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", errors.New("cannot determine home directory; specify -bin-dir")
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(home, "AppData", "Local", "Magnolia", "bin"), nil
	}
	return filepath.Join(home, ".local", "bin"), nil
}

func isMagnoliaModule(mod []byte) bool {
	return strings.TrimSpace(strings.SplitN(string(mod), "\n", 2)[0]) == "module github.com/spcfork/magnolia"
}

func readLicenses(src string) ([]byte, error) {
	var out bytes.Buffer
	for _, name := range licenseFiles {
		data, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(name)))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		fmt.Fprintf(&out, "===== %s =====\n\n", name)
		out.Write(data)
		out.WriteString("\n\n")
	}
	return out.Bytes(), nil
}

func checkDestination(path string, force bool) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("refusing to replace non-regular file %s", path)
	}
	if !force {
		return fmt.Errorf("%s already exists; use -force to replace it", path)
	}
	return nil
}

// install stages the build and notices in the destination filesystem, and
// restores existing files if replacing either destination fails.
func install(src, bin string, force bool, out io.Writer) error {
	src, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	bin, err = filepath.Abs(bin)
	if err != nil {
		return err
	}
	mod, err := os.ReadFile(filepath.Join(src, "go.mod"))
	if err != nil || !isMagnoliaModule(mod) {
		return fmt.Errorf("%s is not a Magnolia source checkout", src)
	}
	licenses, err := readLicenses(src)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(bin, 0755); err != nil {
		return fmt.Errorf("create bin directory: %w", err)
	}
	binary := "magnolia"
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	names := []string{binary, "magnolia-licenses.txt"}
	for _, name := range names {
		if err := checkDestination(filepath.Join(bin, name), force); err != nil {
			return err
		}
	}
	stage, err := os.MkdirTemp(bin, ".magnolia-install-")
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(stage)
		}
	}()
	cmd := exec.Command("go", "build", "-o", filepath.Join(stage, binary), ".")
	cmd.Dir = src
	// Never silently cross-compile, use a module proxy, or download a toolchain.
	cmd.Env = append(os.Environ(), "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH, "GOPROXY=off", "GOTOOLCHAIN=local")
	cmd.Stdout, cmd.Stderr = out, out
	fmt.Fprintln(out, "Building Magnolia from", src)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build failed: %w", err)
	}
	if err := os.WriteFile(filepath.Join(stage, names[1]), licenses, 0644); err != nil {
		return err
	}
	backed := []string{}
	installed := []string{}
	rollback := func(cause error) error {
		var failures []error
		for _, name := range installed {
			if err := os.Remove(filepath.Join(bin, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
				failures = append(failures, err)
			}
		}
		for _, name := range backed {
			if err := os.Rename(filepath.Join(stage, "old-"+name), filepath.Join(bin, name)); err != nil {
				failures = append(failures, err)
			}
		}
		if len(failures) != 0 {
			cleanup = false // Preserve any backups for manual recovery.
			return errors.Join(cause, fmt.Errorf("rollback incomplete; backups retained in %s: %w", stage, errors.Join(failures...)))
		}
		return cause
	}
	for _, name := range names {
		target := filepath.Join(bin, name)
		// Recheck after the potentially long build.
		if err := checkDestination(target, force); err != nil {
			return rollback(err)
		}
		if _, err := os.Lstat(target); err == nil {
			if err := os.Rename(target, filepath.Join(stage, "old-"+name)); err != nil {
				return rollback(err)
			}
			backed = append(backed, name)
		} else if !errors.Is(err, os.ErrNotExist) {
			return rollback(err)
		}
		if err := os.Rename(filepath.Join(stage, name), target); err != nil {
			return rollback(err)
		}
		installed = append(installed, name)
	}
	fmt.Fprintln(out, "Installed", filepath.Join(bin, binary))
	fmt.Fprintln(out, "Licenses:", filepath.Join(bin, names[1]))
	fmt.Fprintln(out, "Add this directory to your PATH if needed:", bin)
	return nil
}

func main() {
	binDefault, err := defaultBinDir()
	if err != nil {
		binDefault = ""
	}
	bin := flag.String("bin-dir", binDefault, "installation directory (default: per-user bin directory)")
	source := flag.String("source", ".", "path to Magnolia source checkout")
	force := flag.Bool("force", false, "replace an existing Magnolia executable and license file")
	flag.Parse()
	if flag.NArg() != 0 || *bin == "" {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/install [-source checkout] [-bin-dir directory] [-force]")
		os.Exit(2)
	}
	if err := install(*source, *bin, *force, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "install:", err)
		os.Exit(1)
	}
}
