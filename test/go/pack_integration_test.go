package main

import (
	"bytes"
	"context"
	"debug/pe"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/spcfork/magnolia/internal/packvfs"
)

// Pack footer is an independent format oracle, not a production constant.
const packTrailerMagic = "oak \x19\x98\x10\x15"

// Exercise the real CLI and generated executable, rather than testing only
// trailer serialization. The Windows image is structurally checked here;
// executing it requires a Windows runner.
func TestPackExecutableIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("builds host and Windows interpreters")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go toolchain unavailable")
	}
	root := t.TempDir()
	work := filepath.Join(root, "project with spaces")
	if err := os.MkdirAll(filepath.Join(work, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(work, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("entry.oak", "helper := import('./helper.oak')\nvfs := ___packed_vfs()\nraw := bits(vfs.readFile('assets/raw.bin'))\nprint(helper.message + '|' + args().1 + '|' + vfs.readFile('assets/item.txt') + '|' + string(len(raw)) + '/' + string(raw.1))\n")
	write("helper.oak", "message := 'standalone'\n")
	write("assets/item.txt", "embedded")
	write("assets/raw.bin", "\x00\xff")

	run := func(dir string, env []string, name string, args ...string) ([]byte, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = dir
		if env != nil {
			cmd.Env = append(os.Environ(), env...)
		}
		out, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			t.Fatalf("timed out running %s: %s", name, out)
		}
		return out, err
	}
	build := func(output string, env []string) {
		t.Helper()
		out, err := run("", env, goTool, "build", "-o", output, ".")
		if err != nil {
			t.Fatalf("go build: %v\n%s", err, out)
		}
	}
	host := filepath.Join(root, "magnolia")
	app := filepath.Join(work, "application")
	if runtime.GOOS == "windows" {
		host += ".exe"
		app += ".exe"
	}
	build(host, nil)
	pack := func(output, interp string) ([]byte, error) {
		args := []string{"--no-hints", "pack", "--entry", filepath.Join(work, "entry.oak"), "--output", output,
			"--includeVFS", "assets:" + filepath.ToSlash(filepath.Join(work, "assets"))}
		if interp != "" {
			args = append(args, "--interp", interp)
		}
		return run(root, nil, host, args...)
	}
	if out, err := pack(app, ""); err != nil {
		t.Fatalf("host pack: %v\n%s", err, out)
	}
	// Execute from another working directory after hiding the original source.
	if err := os.Rename(work, work+"-hidden"); err != nil {
		t.Fatal(err)
	}
	hiddenApp := filepath.Join(work+"-hidden", filepath.Base(app))
	if out, err := run(root, nil, hiddenApp, "argument"); err != nil || string(out) != "standalone|argument|embedded|2/255" {
		t.Fatalf("packed executable: %v\n%s", err, out)
	}
	if err := os.Rename(work+"-hidden", work); err != nil {
		t.Fatal(err)
	}
	// The same lookup works in ordinary bundled Oak, where the VFS is
	// initialized in the bundle instead of supplied by a packed trailer.
	write("vfs-entry.oak", "vfs := ___packed_vfs()\nraw := bits(vfs.readFile('assets/raw.bin'))\nprint(vfs.readFile('assets/item.txt') + '|' + string(len(raw)) + '/' + string(raw.1))\n")
	bundle := filepath.Join(work, "vfs-bundle.oak")
	if out, err := run(root, nil, host, "--no-hints", "build", "--entry", filepath.Join(work, "vfs-entry.oak"), "--output", bundle, "--includeVFS", "assets:"+filepath.ToSlash(filepath.Join(work, "assets"))); err != nil {
		t.Fatalf("VFS bundle build: %v\n%s", err, out)
	}
	if out, err := run(root, nil, host, "--no-hints", bundle); err != nil || string(out) != "embedded|2/255" {
		t.Fatalf("VFS bundle execution: %v\n%s", err, out)
	}
	write("entry.oak", "not valid (\n")
	write("existing", "keep this")
	if out, err := pack(filepath.Join(work, "existing"), ""); err == nil || !strings.Contains(string(out), "Build failed") {
		t.Fatalf("invalid source was accepted: %v\n%s", err, out)
	}
	if data, err := os.ReadFile(filepath.Join(work, "existing")); err != nil || string(data) != "keep this" {
		t.Fatalf("failed pack changed existing output: %q %v", data, err)
	}
	entries, err := os.ReadDir(work)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".magnolia-pack-") {
			t.Fatalf("staging directory was not removed: %s", entry.Name())
		}
	}
	write("entry.oak", "print('windows')\n")
	winInterp := filepath.Join(root, "windows-interpreter.exe")
	build(winInterp, []string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"})
	winApp := filepath.Join(work, "application.exe")
	if out, err := pack(winApp, winInterp); err != nil {
		t.Fatalf("cross-platform pack: %v\n%s", err, out)
	}
	peFile, err := pe.Open(winApp)
	if err != nil {
		t.Fatalf("packed Windows image is not PE: %v", err)
	}
	if peFile.FileHeader.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
		t.Errorf("unexpected PE machine: %x", peFile.FileHeader.Machine)
	}
	peFile.Close()
	binary, err := os.ReadFile(winApp)
	if err != nil {
		t.Fatal(err)
	}
	end, files, err := packvfs.ReadTrailer(bytes.NewReader(binary), int64(len(binary)))
	if err != nil || string(files["assets/item.txt"]) != "embedded" || !bytes.Equal(files["assets/raw.bin"], []byte{0, 255}) || end < 8 ||
		string(binary[end-8:end]) != packTrailerMagic {
		t.Fatalf("invalid Windows pack trailer: end=%d files=%v err=%v", end, files, err)
	}
}
