package main

import (
	"bytes"
	"context"
	"debug/pe"
	"encoding/binary"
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
	if out, err := run(nil, host, "tools/package-oak-installer.oak", "windows-amd64", launcher, filepath.Join(dir, "gui-payload.exe")); err == nil || !strings.Contains(string(out), "console executable") {
		t.Fatalf("GUI runtime payload should be rejected: %v: %s", err, out)
	}
	if out, err := run(nil, host, "tools/package-oak-installer.oak", "windows-amd64", target, setup); err != nil {
		t.Fatalf("package: %v: %s", err, out)
	}
	existing := filepath.Join(dir, "existing-output")
	if err := os.WriteFile(existing, []byte("do not replace"), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := run(nil, host, "tools/package-oak-installer.oak", "windows-amd64", target, existing); err == nil {
		t.Fatalf("packager accepted existing output: %s", out)
	}
	if got, err := os.ReadFile(existing); err != nil || string(got) != "do not replace" {
		t.Fatalf("packager modified existing output: %q, %v", got, err)
	}
	if runtime.GOOS != "windows" {
		link := filepath.Join(dir, "dangling-output")
		linkTarget := filepath.Join(dir, "must-not-create")
		if err := os.Symlink(linkTarget, link); err != nil {
			t.Fatal(err)
		}
		if out, err := run(nil, host, "tools/package-oak-installer.oak", "windows-amd64", target, link); err == nil {
			t.Fatalf("packager accepted dangling symlink output: %s", out)
		}
		if _, err := os.Lstat(linkTarget); !os.IsNotExist(err) {
			t.Fatalf("packager created dangling symlink target: %v", err)
		}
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
	if len(packed) >= len(targetData)+(1<<20) {
		t.Fatal("installer embeds a second runtime")
	}
	prefix := append([]byte(nil), packed[:len(targetData)]...)
	peOffset := int(binary.LittleEndian.Uint32(prefix[60:]))
	subsystem := peOffset + 24 + 68
	if binary.LittleEndian.Uint16(prefix[subsystem:]) != 2 {
		t.Fatal("GUI subsystem patch missing")
	}
	binary.LittleEndian.PutUint16(prefix[subsystem:], 3)
	if !bytes.Equal(prefix, targetData) {
		t.Fatal("Windows runtime is not exactly reconstructible")
	}
	if bytes.Contains(packed[len(targetData):], targetData) {
		t.Fatal("VFS still embeds the runtime")
	}
	if out, err := run(nil, host, "tools/package-oak-installer.oak", "windows-amd64", setup, filepath.Join(dir, "nested.exe")); err == nil || !strings.Contains(string(out), "already packed") {
		t.Fatalf("nested installer accepted: %v: %s", err, out)
	}
	if python != "" {
		if out, err := run(nil, python, "tools/package-web-installer.py", "--runtime", setup, "--url", "https://example.com/runtime", "--target", "windows-amd64", "--output", filepath.Join(dir, "nested-web.exe")); err == nil || !strings.Contains(string(out), "packed") {
			t.Fatalf("web packer accepted installer payload: %v: %s", err, out)
		}
		if out, err := run(nil, python, "tools/package-web-installer.py", "--runtime", launcher, "--url", "https://example.com/runtime", "--target", "windows-amd64", "--output", filepath.Join(dir, "gui-web.exe")); err == nil || !strings.Contains(string(out), "console executable") {
			t.Fatalf("web packer accepted GUI runtime: %v: %s", err, out)
		}
	} else {
		t.Log("Python unavailable; legacy web packer validation not run")
	}
	signed := append([]byte(nil), targetData...)
	binary.LittleEndian.PutUint32(signed[peOffset+24+144:], 1)
	signedPath := filepath.Join(dir, "signed.exe")
	if err := os.WriteFile(signedPath, signed, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := run(nil, host, "tools/package-oak-installer.oak", "windows-amd64", signedPath, filepath.Join(dir, "signed-setup.exe")); err == nil || !strings.Contains(string(out), "signed PE") {
		t.Fatalf("signed runtime accepted: %v: %s", err, out)
	}
	hostPacked := filepath.Join(dir, "host-packed")
	if runtime.GOOS == "windows" {
		hostPacked += ".exe"
	}
	if err := os.WriteFile(hostPacked, append(hostData, packed[len(targetData):]...), 0755); err != nil {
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
	packageArgs := []string{"tools/package-oak-installer.oak", platform, host, hostSetup}
	if out, err := run(nil, host, packageArgs...); err != nil {
		t.Fatalf("host package: %v: %s", err, out)
	}
	if out, err := run(nil, host, "--installer", "--install-to", filepath.Join(dir, "direct-runtime")); err != nil {
		t.Fatalf("runtime built-in installer: %v: %s", err, out)
	}
	name := "magnolia"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if installed, err := os.ReadFile(filepath.Join(dir, "direct-runtime", name)); err != nil || !bytes.Equal(installed, hostData) {
		t.Fatalf("built-in installer did not install its clean image: %v", err)
	}
	if out, err := run(nil, hostSetup, "--inspect-payload"); err != nil || !strings.Contains(string(out), ":ok") {
		t.Fatalf("payload inspection: %v: %s", err, out)
	}
	dest := filepath.Join(dir, "install directory")
	if out, err := run(nil, hostSetup, "--install-to", dest); err != nil {
		t.Fatalf("installation: %v: %s", err, out)
	}
	actual, err := os.ReadFile(filepath.Join(dest, name))
	if err != nil || !bytes.Equal(actual, hostData) {
		t.Fatalf("installed bytes mismatch: %v", err)
	}
	if out, err := run(nil, filepath.Join(dest, name), "eval", "1 + 1"); err != nil || strings.TrimSpace(string(out)) != "2" {
		t.Fatalf("installed runtime did not execute: %v: %s", err, out)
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
