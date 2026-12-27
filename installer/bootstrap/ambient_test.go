package main

import (
	"hash/crc32"
	"testing"
)

func TestBootstrapAmbientDeterministicAndBounded(t *testing.T) {
	a, b := newBootstrapAmbient(), newBootstrapAmbient()
	first, same := a.background(), b.background()
	if first != same {
		t.Fatal("shader is not deterministic")
	}
	if first[0] != 246 || first[1] != 249 || first[2] != 249 {
		t.Fatalf("background %v", first[:4])
	}
	if got := crc32.ChecksumIEEE(first[:]); got != 0xf493b578 {
		t.Fatalf("initial shader checksum: %08x", got)
	}
	for i := 0; i < 100; i++ {
		a.step()
	}
	next := a.background()
	if got := crc32.ChecksumIEEE(next[:]); got != 0x4aa7c37e {
		t.Fatalf("later shader checksum: %08x", got)
	}
	if first == next {
		t.Fatal("shader did not animate")
	}
	for i := 3; i < len(next); i += 4 {
		if next[i] != 0 {
			t.Fatal("unexpected DIB padding")
		}
	}
	if contourY(5, 550, 1.2) == contourY(5, 550, 2.4) {
		t.Fatal("contour did not move")
	}
}
