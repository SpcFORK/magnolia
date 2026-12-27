package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// Native Windows: stream the clean runtime over TLS and run its built-in Oak
// installer with CREATE_NO_WINDOW. The client trusts only this test server;
// no system trust store or real user PATH is changed.
func TestWebRunInstallsCleanRuntimeWindows(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a Magnolia runtime")
	}
	dir := t.TempDir()
	image := filepath.Join(dir, "runtime.exe")
	cmd := exec.Command("go", "build", "-o", image, "../..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("runtime build: %v: %s", err, out)
	}
	raw, err := os.ReadFile(image)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	var tamper atomic.Bool
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if tamper.Load() {
			modified := append([]byte(nil), raw...)
			modified[len(modified)-1] ^= 1
			_, _ = w.Write(modified)
			return
		}
		_, _ = w.Write(raw)
	}))
	defer server.Close()
	oldURL, oldHash, oldSize := runtimeURL, runtimeSHA256, runtimeSize
	defer func() { runtimeURL, runtimeSHA256, runtimeSize = oldURL, oldHash, oldSize }()
	runtimeURL, runtimeSHA256, runtimeSize = server.URL+"/magnolia.exe", fmt.Sprintf("%x", sum), fmt.Sprint(len(raw))
	dest := filepath.Join(dir, "install space 東京")
	if err := runWithClient([]string{"--install-to", dest}, server.Client()); err != nil {
		t.Fatalf("direct install: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "magnolia.exe"))
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("runtime mismatch: %v", err)
	}
	notices, err := os.ReadFile(filepath.Join(dest, "magnolia-licenses.txt"))
	if err != nil || !bytes.Contains(notices, []byte("internal/websocket/LICENSE")) {
		t.Fatalf("notices: %v", err)
	}
	if err := runWithClient([]string{"--install-to", dest, "--replace"}, server.Client()); err != nil {
		t.Fatalf("replacement: %v", err)
	}
	if err := runWithClient([]string{"--check-window"}, server.Client()); err != nil {
		t.Fatalf("native installer window: %v", err)
	}
	if requests.Load() != 3 {
		t.Fatalf("downloaded %d times", requests.Load())
	}
	tamper.Store(true)
	rejected := filepath.Join(dir, "rejected")
	err = runWithClient([]string{"--install-to", rejected}, server.Client())
	if err == nil || !strings.Contains(err.Error(), "SHA-256 verification") {
		t.Fatalf("corruption accepted: %v", err)
	}
	if _, err := os.Stat(rejected); !os.IsNotExist(err) {
		t.Fatal("corrupted runtime was launched")
	}
}
