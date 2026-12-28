// Magnolia's network bootstrapper downloads the clean Magnolia runtime once,
// verifies it, then runs its built-in installer interface.
package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

// Set by the release packaging script. Never accept these values from the
// command line or from an unverified network manifest.
var runtimeURL, runtimeSHA256, runtimeSize string

const maxInstallerSize int64 = 128 << 20

func validateConfig(rawURL, digest, size string) (int64, []byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return 0, nil, errors.New("installer URL must be HTTPS without credentials or a fragment")
	}
	hash, err := hex.DecodeString(digest)
	if err != nil || len(hash) != sha256.Size {
		return 0, nil, errors.New("invalid pinned installer SHA-256")
	}
	n, err := strconv.ParseInt(size, 10, 64)
	if err != nil || n <= 0 || n > maxInstallerSize {
		return 0, nil, errors.New("invalid pinned installer size")
	}
	return n, hash, nil
}

// progressPercent is based on the pinned length, not an untrusted response header.
func progressPercent(done, total int64) (int, bool) {
	if total <= 0 {
		return 0, false
	}
	if done <= 0 {
		return 0, true
	}
	if done >= total {
		return 100, true
	}
	return int(done * 100 / total), true
}

// progressWriter counts bytes saved, rather than trusting server headers.
// A complete transfer is still verified before the installer can be launched.
type progressWriter struct {
	dst         io.Writer
	done, total int64
	update      func(int64, int64)
}

func (w *progressWriter) Write(p []byte) (int, error) {
	n, err := w.dst.Write(p)
	w.done += int64(n)
	if w.update != nil {
		w.update(w.done, w.total)
	}
	return n, err
}

func download(ctx context.Context, client *http.Client, rawURL, digest, size, dest string, update func(int64, int64)) (err error) {
	n, expected, err := validateConfig(rawURL, digest, size)
	if err != nil {
		return err
	}
	if update != nil {
		update(0, n)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != n {
		return errors.New("download size does not match pinned size")
	}
	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if err != nil {
		return fmt.Errorf("create temporary installer: %w", err)
	}
	defer func() {
		if err != nil {
			os.Remove(dest)
		}
	}()
	h := sha256.New()
	writer := &progressWriter{dst: io.MultiWriter(f, h), total: n, update: update}
	count, copyErr := io.Copy(writer, io.LimitReader(resp.Body, n+1))
	closeErr := f.Close()
	if copyErr != nil {
		return fmt.Errorf("download interrupted: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("saving download: %w", closeErr)
	}
	if count != n {
		return errors.New("download size does not match pinned size")
	}
	if subtle.ConstantTimeCompare(h.Sum(nil), expected) != 1 {
		return errors.New("download failed SHA-256 verification")
	}
	return nil
}

func downloadClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 || req.URL.Scheme != "https" || req.URL.User != nil {
			return errors.New("unsafe download redirect")
		}
		return nil
	}}
}

func run(args []string) error { return runWithClient(args, downloadClient()) }

// The client parameter permits a trusted local TLS server in integration tests;
// production always uses downloadClient's HTTPS-only redirect policy.
func runWithClient(args []string, client *http.Client) error {
	if _, _, err := validateConfig(runtimeURL, runtimeSHA256, runtimeSize); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "magnolia-setup-*")
	if err != nil {
		return fmt.Errorf("create temporary directory: %w", err)
	}
	defer os.RemoveAll(dir)
	name := "magnolia"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(dir, name)
	if err := withProgress(func(update func(int64, int64)) error {
		return download(context.Background(), client, runtimeURL, runtimeSHA256, runtimeSize, path, update)
	}); err != nil {
		return err
	}
	cmd := exec.Command(path, append([]string{"--installer"}, args...)...)
	configureInstallerCommand(cmd)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("installer did not complete: %w", err)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		reportError(err.Error())
		os.Exit(1)
	}
}
