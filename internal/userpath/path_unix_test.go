//go:build !windows

package userpath

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallerUserProfile(t *testing.T) {
	home := t.TempDir()
	profile := filepath.Join(home, ".profile")
	original := []byte("# existing profile\nexport OTHER=ok\n")
	if err := os.WriteFile(profile, original, 0640); err != nil {
		t.Fatal(err)
	}
	dir := "/tmp/a'b $(touch injected) [*]"
	changed, _, err := installerUpdateProfile(profile, dir)
	if err != nil || !changed {
		t.Fatalf("initial update: %v", err)
	}
	first, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(first, original) {
		t.Fatal("existing profile changed")
	}
	changed, _, err = installerUpdateProfile(profile, dir)
	if err != nil || changed {
		t.Fatalf("repeat update: changed %v, %v", changed, err)
	}
	second, _ := os.ReadFile(profile)
	if !bytes.Equal(first, second) {
		t.Fatal("repeat changed profile")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh unavailable")
	}
	cmd := exec.Command(sh, "-c", ". \"$1\"; . \"$1\"; printf '%s' \"$PATH\"", "sh", profile)
	cmd.Dir = home
	cmd.Env = []string{"PATH=/usr/bin"}
	out, err := cmd.Output()
	if err != nil || string(out) != "/usr/bin:"+dir {
		t.Fatalf("profile execution: %q %v", out, err)
	}
	if _, err := os.Stat(filepath.Join(home, "injected")); !os.IsNotExist(err) {
		t.Fatal("injected command executed")
	}
	changed, _, err = installerUpdateProfile(profile, "/new/magnolia/bin")
	if err != nil || !changed {
		t.Fatalf("change destination: %v", err)
	}
	updated, _ := os.ReadFile(profile)
	if strings.Count(string(updated), pathStart) != 1 || bytes.Contains(updated, []byte(dir)) {
		t.Fatal("old managed entry retained")
	}
	st, _ := os.Stat(profile)
	if st.Mode().Perm() != 0640 {
		t.Fatalf("mode changed: %v", st.Mode())
	}
}

func TestInstallerUserProfileRejectsUnsafe(t *testing.T) {
	home := t.TempDir()
	profile := filepath.Join(home, ".profile")
	target := filepath.Join(home, "target")
	os.WriteFile(target, []byte("keep"), 0600)
	if err := os.Symlink(target, profile); err != nil {
		t.Fatal(err)
	}
	if _, _, err := installerUpdateProfile(profile, "/bin"); err == nil {
		t.Fatal("symlink accepted")
	}
	data, _ := os.ReadFile(target)
	if string(data) != "keep" {
		t.Fatal("symlink target changed")
	}
	for _, dir := range []string{"relative", "/bad:path", "/bad\npath"} {
		if _, err := installerProfileContents(nil, dir); err == nil {
			t.Errorf("accepted %q", dir)
		}
	}
	if _, err := installerProfileContents([]byte(pathStart), "/bin"); err == nil {
		t.Fatal("accepted malformed block")
	}
}
