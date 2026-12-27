package main

import (
	"bytes"
	"hash/crc32"
	"testing"
)

func TestBootstrapAmbientDeterministicAndBounded(t *testing.T) {
	a, b := newBootstrapAmbient(), newBootstrapAmbient()
	first, same := a.background(), b.background()
	if first != same {
		t.Fatal("field must be deterministic")
	}
	// The reference frames come from installer-view.backgroundBytes after
	// the same 12 and 112 fixed steps in the Oak interpreter.
	if got := crc32.ChecksumIEEE(first[:]); got != 0x84ab159b {
		t.Fatalf("initial Oak reference differs: %08x", got)
	}
	for i := 0; i < 100; i++ {
		a.step()
	}
	next := a.background()
	if got := crc32.ChecksumIEEE(next[:]); got != 0x4dd0457c {
		t.Fatalf("later Oak reference differs: %08x", got)
	}
	if bytes.Equal(first[:], next[:]) {
		t.Fatal("field did not animate")
	}
	if len(a.particles) > 400 {
		t.Fatalf("particle count grew without bound: %d", len(a.particles))
	}
	for i := 3; i < len(next); i += 4 {
		if next[i] != 0 {
			t.Fatal("unexpected DIB padding")
		}
	}
}
