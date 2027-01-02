package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDownloadVerified(t *testing.T) {
	body := []byte("verified installer bytes")
	sum := sha256.Sum256(body)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer server.Close()
	digest := hex.EncodeToString(sum[:])
	for _, tc := range []struct {
		name, digest, size string
		wantError          bool
	}{
		{"valid", digest, fmt.Sprint(len(body)), false},
		{"wrong digest", strings.Repeat("0", 64), fmt.Sprint(len(body)), true},
		{"too short", digest, fmt.Sprint(len(body) + 1), true},
		{"too long", digest, fmt.Sprint(len(body) - 1), true},
		{"invalid digest", "no", fmt.Sprint(len(body)), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), "setup")
			err := download(context.Background(), server.Client(), server.URL, tc.digest, tc.size, dest, nil)
			if (err != nil) != tc.wantError {
				t.Fatalf("download: %v", err)
			}
			b, readErr := os.ReadFile(dest)
			if tc.wantError && !os.IsNotExist(readErr) {
				t.Fatalf("failed download remains: %v", readErr)
			}
			if !tc.wantError && (readErr != nil || string(b) != string(body)) {
				t.Fatalf("wrong data: %v", readErr)
			}
		})
	}
}

func TestDownloadInterruptedAndExistingFile(t *testing.T) {
	body := []byte("test")
	sum := sha256.Sum256(body)
	digest := hex.EncodeToString(sum[:])
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4")
		w.Write(body[:2])
	}))
	defer server.Close()
	dest := filepath.Join(t.TempDir(), "setup")
	if err := download(context.Background(), server.Client(), server.URL, digest, "4", dest, nil); err == nil {
		t.Fatal("interrupted download accepted")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("partial file remains: %v", err)
	}
	if err := os.WriteFile(dest, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := download(context.Background(), server.Client(), server.URL, digest, "4", dest, nil); err == nil {
		t.Fatal("existing file overwritten")
	}
	b, _ := os.ReadFile(dest)
	if string(b) != "existing" {
		t.Fatal("existing file changed")
	}
}

func TestValidateConfig(t *testing.T) {
	hash := strings.Repeat("a", 64)
	for _, raw := range []string{"http://example.com/a", "https://user:pass@example.com/a", "https://example.com/a#fragment", "https:///missing"} {
		if _, _, err := validateConfig(raw, hash, "4"); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	for _, size := range []string{"0", "-1", "134217729", "bad"} {
		if _, _, err := validateConfig("https://example.com/a", hash, size); err == nil {
			t.Errorf("accepted size %q", size)
		}
	}
}

func TestRedirectPolicy(t *testing.T) {
	policy := downloadClient().CheckRedirect
	original, _ := http.NewRequest("GET", "https://example.com", nil)
	for _, raw := range []string{"http://example.com/installer", "https://user@example.com/installer"} {
		req, err := http.NewRequest("GET", raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		if policy(req, []*http.Request{original}) == nil {
			t.Errorf("accepted %s", raw)
		}
	}
	next, _ := http.NewRequest("GET", "https://example.com/installer", nil)
	if policy(next, []*http.Request{original}) != nil {
		t.Fatal("safe redirect rejected")
	}
	if policy(next, make([]*http.Request, 10)) == nil {
		t.Fatal("redirect limit not enforced")
	}
}

// Build the real pinned executable, then fetch and execute an HTTPS test
// payload. The only trust root added here is the local test server's cert.
func TestBootstrapEndToEnd(t *testing.T) {
	if testing.Short() || runtime.GOOS == "windows" {
		t.Skip("builds a Unix bootstrapper and executes a shell fixture")
	}
	payload := []byte("#!/bin/sh\n[ \"$1\" = --installer ] || exit 3\nprintf '%s' \"$2\" > \"$3\"\n")
	sum := sha256.Sum256(payload)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(payload) }))
	defer server.Close()
	dir := t.TempDir()
	cert := filepath.Join(dir, "test-ca.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(dir, "bootstrap")
	flags := fmt.Sprintf("-X=main.runtimeURL=%s -X=main.runtimeSHA256=%x -X=main.runtimeSize=%d", server.URL, sum, len(payload))
	build := exec.Command("go", "build", "-ldflags="+flags, "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}
	marker := filepath.Join(dir, "result")
	cmd := exec.Command(binary, "forwarded argument", marker)
	cmd.Env = append(os.Environ(), "SSL_CERT_FILE="+cert)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("run: %v: %s", err, out)
	}
	data, err := os.ReadFile(marker)
	if err != nil || string(data) != "forwarded argument" {
		t.Fatalf("argument was not passed to child: %s: %v", data, err)
	}
}

func TestDownloadReportsBytes(t *testing.T) {
	body := []byte(strings.Repeat("Magnolia", 16384))
	sum := sha256.Sum256(body)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		for offset := 0; offset < len(body); offset += 8192 {
			_, _ = w.Write(body[offset : offset+8192])
			w.(http.Flusher).Flush()
		}
	}))
	defer server.Close()
	var samples []int64
	err := download(context.Background(), server.Client(), server.URL, fmt.Sprintf("%x", sum), fmt.Sprint(len(body)), filepath.Join(t.TempDir(), "setup"), func(done, total int64) {
		if total != int64(len(body)) {
			t.Errorf("incorrect total: %d", total)
		}
		samples = append(samples, done)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) < 3 || samples[0] != 0 || samples[len(samples)-1] != int64(len(body)) {
		t.Fatalf("bad progress samples: %v", samples)
	}
	for i := 1; i < len(samples); i++ {
		if samples[i] < samples[i-1] {
			t.Fatalf("progress decreased: %v", samples)
		}
	}
}

func TestProgressPercent(t *testing.T) {
	for _, tc := range []struct {
		done, total int64
		want        int
		valid       bool
	}{
		{0, 100, 0, true}, {42, 100, 42, true}, {100, 100, 100, true}, {101, 100, 100, true}, {-1, 100, 0, true}, {1, 0, 0, false},
	} {
		got, valid := progressPercent(tc.done, tc.total)
		if got != tc.want || valid != tc.valid {
			t.Errorf("%d/%d: got %d,%v", tc.done, tc.total, got, valid)
		}
	}
}

// Exercise the real network launcher against a clean Magnolia runtime, not an
// installer executable. The locally trusted TLS server also tests tampering.
func TestWebLauncherInstallsCleanRuntime(t *testing.T) {
	if testing.Short() || runtime.GOOS == "windows" {
		t.Skip("builds the runtime and uses a local Unix TLS trust root")
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 unavailable")
	}
	platform := runtime.GOOS + "-" + runtime.GOARCH
	switch platform {
	case "linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64":
	default:
		t.Skip("unsupported target")
	}
	dir := t.TempDir()
	runtimePath := filepath.Join(dir, "runtime")
	build := exec.Command("go", "build", "-o", runtimePath, "../..")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("runtime build: %v: %s", err, out)
	}
	raw, err := os.ReadFile(runtimePath)
	if err != nil {
		t.Fatal(err)
	}
	var tamper atomic.Bool
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if tamper.Load() {
			corrupted := append([]byte(nil), raw...)
			corrupted[len(corrupted)-1] ^= 1
			_, _ = w.Write(corrupted)
			return
		}
		_, _ = w.Write(raw)
	}))
	defer server.Close()
	cert := filepath.Join(dir, "test-ca.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	bootstrap := filepath.Join(dir, "web-setup")
	pack := exec.Command(python, "../../tools/package-web-installer.py", "--runtime", runtimePath, "--target", platform, "--url", server.URL+"/magnolia", "--output", bootstrap)
	if out, err := pack.CombinedOutput(); err != nil {
		t.Fatalf("bootstrap package: %v: %s", err, out)
	}
	home := filepath.Join(dir, "home")
	if err := os.Mkdir(home, 0700); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "installed")
	run := func(args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, bootstrap, args...)
		cmd.Env = append(os.Environ(), "SSL_CERT_FILE="+cert, "HOME="+home)
		out, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			t.Fatalf("bootstrap timed out: %s", out)
		}
		return out, err
	}
	out, err := run("--install-to", dest, "--add-to-path")
	if err != nil || !strings.Contains(string(out), "100%") {
		t.Fatalf("install: %v: %s", err, out)
	}
	installed, err := os.ReadFile(filepath.Join(dest, "magnolia"))
	if err != nil || !bytes.Equal(installed, raw) {
		t.Fatalf("installed runtime differs: %v", err)
	}
	notices, err := os.ReadFile(filepath.Join(dest, "magnolia-licenses.txt"))
	if err != nil || !bytes.Contains(notices, []byte("internal/websocket/LICENSE")) {
		t.Fatalf("notices missing: %v", err)
	}
	profile := filepath.Join(home, ".profile")
	first, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	out, err = run("--install-to", dest, "--replace", "--add-to-path")
	if err != nil {
		t.Fatalf("replacement: %v: %s", err, out)
	}
	second, _ := os.ReadFile(profile)
	if !bytes.Equal(first, second) {
		t.Fatal("PATH duplicated")
	}
	if requests.Load() != 2 {
		t.Fatalf("expected one raw runtime download per install, got %d", requests.Load())
	}
	tamper.Store(true)
	rejected := filepath.Join(dir, "rejected")
	out, err = run("--install-to", rejected)
	if err == nil || !strings.Contains(string(out), "SHA-256 verification") {
		t.Fatalf("corrupted runtime accepted: %v: %s", err, out)
	}
	if _, err := os.Stat(rejected); !os.IsNotExist(err) {
		t.Fatal("tampered download reached installer")
	}
}
