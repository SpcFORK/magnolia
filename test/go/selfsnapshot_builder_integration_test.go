package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Snapshot trailer magic is pinned independently as a format oracle.
const snapshotTrailerMagic = "mgsnap\x01\x00\x00\x00"

func TestSnapshotBuilderIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the CLI and generated programs")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go unavailable")
	}
	dir := t.TempDir()
	cli := filepath.Join(dir, "magnolia")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	run := func(t *testing.T, command string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		defer cancel()
		out, err := exec.CommandContext(ctx, command, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", command, args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run(t, goTool, "build", "-o", cli, ".")
	payload := []byte{0x82}
	add := func(s string) {
		payload = append(payload, 0xdb)
		var size [4]byte
		binary.BigEndian.PutUint32(size[:], uint32(len(s)))
		payload = append(payload, size[:]...)
		payload = append(payload, s...)
	}
	add("lib/snapshot-probe.oak")
	add("mc answer(_) '40 + 2'\nfn value() answer(0)\n")
	add("lib/gui-color.oak")
	add("fn colorR(x) 4242\n")
	f, err := os.OpenFile(cli, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write(append(payload, []byte(fmt.Sprintf("%24d%s", len(payload), snapshotTrailerMagic))...)); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(dir, "entry.oak")
	source := "p := import('snapshot-probe')\nc := import('gui-color')\nprint(string([p.value(), c.colorR(0)]))\n"
	if err := os.WriteFile(entry, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	check := func(t *testing.T, label, got string) {
		t.Helper()
		if got != "[42, 4242]" {
			t.Fatalf("%s: got %q", label, got)
		}
	}
	for _, mode := range []string{"-n", "-b"} {
		check(t, mode, run(t, cli, "--no-hints", mode, entry))
	}
	t.Run("JavaScript", func(t *testing.T) {
		node, err := exec.LookPath("node")
		if err != nil {
			t.Skip("Node unavailable")
		}
		bundle := filepath.Join(dir, "snapshot.js")
		run(t, cli, "--no-hints", "build", "--entry", entry, "--output", bundle, "--web")
		check(t, "JavaScript", run(t, node, bundle))
	})
	t.Run("Go", func(t *testing.T) {
		bundle := filepath.Join(dir, "snapshot.go")
		run(t, cli, "--no-hints", "build", "--entry", entry, "--output", bundle, "--go")
		check(t, "generated Go", run(t, goTool, "run", bundle))
	})
}
