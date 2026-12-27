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
)

// Exercise the pinned Oak entry, the real packed VFS, and the real target
// payload. On Windows, also run the installation path on the native OS.
func TestOakInstallerPackedIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("builds two interpreters")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go unavailable")
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		python, err = exec.LookPath("python")
	}
	if err != nil {
		t.Skip("Python unavailable")
	}
	dir := t.TempDir()
	run := func(env []string, name string, args ...string) ([]byte, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, name, args...)
		if env != nil {
			cmd.Env = append(os.Environ(), env...)
		}
		out, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			t.Fatalf("%s timed out: %s", name, out)
		}
		return out, err
	}
	host := filepath.Join(dir, "host")
	if runtime.GOOS == "windows" {
		host += ".exe"
	}
	if out, err := run(nil, goTool, "build", "-o", host, "."); err != nil {
		t.Fatalf("host build: %v: %s", err, out)
	}
	target := filepath.Join(dir, "target.exe")
	if out, err := run([]string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"}, goTool, "build", "-o", target, "."); err != nil {
		t.Fatalf("target build: %v: %s", err, out)
	}
	launcher := filepath.Join(dir, "launcher.exe")
	if out, err := run([]string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"}, goTool, "build", "-ldflags=-H=windowsgui", "-o", launcher, "."); err != nil {
		t.Fatalf("GUI launcher build: %v: %s", err, out)
	}
	setup := filepath.Join(dir, "setup.exe")
	if out, err := run(nil, python, "tools/package-oak-installer.py", "--interp", target, "--output", filepath.Join(dir, "missing-launcher.exe")); err == nil || !strings.Contains(string(out), "requires --launcher") {
		t.Fatalf("missing GUI launcher should be rejected: %v: %s", err, out)
	}
	if out, err := run(nil, python, "tools/package-oak-installer.py", "--interp", target, "--launcher", target, "--output", filepath.Join(dir, "console-launcher.exe")); err == nil || !strings.Contains(string(out), "requires --launcher") {
		t.Fatalf("console launcher should be rejected: %v: %s", err, out)
	}
	if out, err := run(nil, python, "tools/package-oak-installer.py", "--interp", launcher, "--launcher", launcher, "--output", filepath.Join(dir, "gui-payload.exe")); err == nil || !strings.Contains(string(out), "console-subsystem") {
		t.Fatalf("GUI runtime payload should be rejected: %v: %s", err, out)
	}
	if out, err := run(nil, python, "tools/package-oak-installer.py", "--interp", target, "--launcher", launcher, "--output", setup); err != nil {
		t.Fatalf("package: %v: %s", err, out)
	}
	f, err := pe.Open(setup)
	if err != nil {
		t.Fatal(err)
	}
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
		t.Errorf("unexpected target machine: %x", f.Machine)
	}
	if header, ok := f.OptionalHeader.(*pe.OptionalHeader64); !ok || header.Subsystem != 2 {
		t.Error("installer launcher is not a Windows GUI executable")
	}
	f.Close()
	packed, err := os.ReadFile(setup)
	if err != nil {
		t.Fatal(err)
	}
	targetData, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	hostData, err := os.ReadFile(host)
	if err != nil {
		t.Fatal(err)
	}
	launcherData, err := os.ReadFile(launcher)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(packed, launcherData) {
		t.Fatal("packed image does not start with GUI launcher")
	}
	if !bytes.Contains(packed[len(launcherData):], targetData) {
		t.Fatal("packed VFS does not contain the console runtime")
	}
	hostPacked := filepath.Join(dir, "host-packed")
	if runtime.GOOS == "windows" {
		hostPacked += ".exe"
	}
	if err := os.WriteFile(hostPacked, append(hostData, packed[len(launcherData):]...), 0755); err != nil {
		t.Fatal(err)
	}
	if out, err := run(nil, hostPacked, "--check-gui"); err != nil || strings.TrimSpace(string(out)) != "true" {
		t.Fatalf("GUI imports: %v: %s", err, out)
	}
	platform := runtime.GOOS + "-" + runtime.GOARCH
	switch platform {
	case "windows-amd64", "linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64":
	default:
		t.Skipf("unsupported host package %s", platform)
	}
	hostSetup := filepath.Join(dir, "host-setup")
	if runtime.GOOS == "windows" {
		hostSetup += ".exe"
	}
	packageArgs := []string{"tools/package-oak-installer.py", "--interp", host, "--target", platform, "--output", hostSetup}
	if platform == "windows-amd64" {
		packageArgs = append(packageArgs, "--launcher", launcher)
	}
	if out, err := run(nil, python, packageArgs...); err != nil {
		t.Fatalf("host package: %v: %s", err, out)
	}
	if out, err := run(nil, hostSetup, "--inspect-payload"); err != nil || !strings.Contains(string(out), ":ok") {
		t.Fatalf("payload inspection: %v: %s", err, out)
	}
	dest := filepath.Join(dir, "install directory")
	if out, err := run(nil, hostSetup, "--install-to", dest); err != nil {
		t.Fatalf("installation: %v: %s", err, out)
	}
	name := "magnolia"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	actual, err := os.ReadFile(filepath.Join(dest, name))
	if err != nil || !bytes.Equal(actual, hostData) {
		t.Fatalf("installed bytes mismatch: %v", err)
	}
	notices, err := os.ReadFile(filepath.Join(dest, "magnolia-licenses.txt"))
	if err != nil {
		t.Fatalf("license notices: %v", err)
	}
	if bytes.Contains(notices, []byte("FLURRY-BSD-3-CLAUSE")) {
		t.Fatal("old Flurry notice was bundled with the independent effect")
	}
	if out, err := run(nil, hostSetup, "--install-to", dest); err == nil {
		t.Fatalf("existing installation overwritten: %s", out)
	}
	if out, err := run(nil, hostSetup, "--install-to", dest, "--replace", "--unexpected"); err == nil {
		t.Fatalf("unexpected arguments should not trigger replacement: %s", out)
	}
	if out, err := run(nil, hostSetup, "--install-to", dest, "--replace"); err != nil {
		t.Fatalf("explicit replacement: %v: %s", err, out)
	}
	matches, err := filepath.Glob(filepath.Join(dest, ".magnolia-pack-*", "old-binary"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("missing old binary backup: %v %v", matches, err)
	}
	if old, err := os.ReadFile(matches[0]); err != nil || !bytes.Equal(old, hostData) {
		t.Fatalf("incorrect old binary backup: %v", err)
	}

	if runtime.GOOS != "windows" {
		home := filepath.Join(dir, "user-home")
		if err := os.Mkdir(home, 0700); err != nil {
			t.Fatal(err)
		}
		env := []string{"HOME=" + home}
		profile := filepath.Join(home, ".profile")
		optOut := filepath.Join(dir, "without-path")
		if out, err := run(env, hostSetup, "--install-to", optOut); err != nil {
			t.Fatalf("opt-out install: %v: %s", err, out)
		}
		if _, err := os.Lstat(profile); !os.IsNotExist(err) {
			t.Fatal("opt-out changed profile")
		}
		optIn := filepath.Join(dir, "path space and 'quote'")
		if out, err := run(env, hostSetup, "--install-to", optIn, "--add-to-path"); err != nil {
			t.Fatalf("PATH opt-in: %v: %s", err, out)
		}
		first, err := os.ReadFile(profile)
		if err != nil {
			t.Fatal(err)
		}
		if out, err := run(env, hostSetup, "--install-to", optIn, "--add-to-path", "--replace"); err != nil {
			t.Fatalf("PATH repeat: %v: %s", err, out)
		}
		second, _ := os.ReadFile(profile)
		if !bytes.Equal(first, second) {
			t.Fatal("repeat altered PATH profile")
		}
		if out, err := run(env, hostSetup, "--install-to", optIn, "--replace", "--replace"); err == nil {
			t.Fatalf("duplicate option accepted: %s", out)
		}
		if err := os.Remove(profile); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(home, "untouched")
		if err := os.WriteFile(target, []byte("keep"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, profile); err != nil {
			t.Fatal(err)
		}
		failureDest := filepath.Join(dir, "path-failure")
		out, err := run(env, hostSetup, "--install-to", failureDest, "--add-to-path")
		if err == nil || !strings.Contains(string(out), "Magnolia is installed") {
			t.Fatalf("missing partial failure: %v %s", err, out)
		}
		if _, err := os.Stat(filepath.Join(failureDest, name)); err != nil {
			t.Fatalf("binary not installed on PATH failure: %v", err)
		}
		contents, _ := os.ReadFile(target)
		if string(contents) != "keep" {
			t.Fatal("profile symlink target changed")
		}
	}
}
