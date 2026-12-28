package main

import (
	"hash/crc32"
	"math"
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

func BenchmarkBootstrapBackground(b *testing.B) {
	a := newBootstrapAmbient()
	for i := 0; i < b.N; i++ {
		a.step()
		_ = a.background()
	}
}

func BenchmarkBootstrapBackgroundRepaint(b *testing.B) {
	a := newBootstrapAmbient()
	for i := 0; i < b.N; i++ {
		_ = a.background()
	}
}

// Compare every pixel with the original equation across many ticks, including
// the constant/animated boundary and repaints at an unchanged time.
func TestBootstrapBackgroundOptimizedParity(t *testing.T) {
	a := newBootstrapAmbient()
	for frame := 0; frame < 160; frame++ {
		if frame == 90 {
			a.t = -7.25
		}
		var expected [ambientWidth * ambientHeight * 4]byte
		for y := 0; y < ambientHeight; y++ {
			for x := 0; x < ambientWidth; x++ {
				blend := clampFloat((float64(x*20)-420)/160, 0, 1)
				wave := (math.Sin(float64(x)*.12+float64(y)*.14+a.t*.45) + 1) * .5
				i := (y*ambientWidth + x) * 4
				expected[i] = byte(246 - int(blend*(9+2*wave)))
				expected[i+1] = byte(249 - int(blend*(7+2*wave)))
				expected[i+2] = byte(249 - int(blend*(14+2*wave)))
			}
		}
		actual := a.background()
		if actual != expected || a.background() != expected {
			t.Fatalf("frame %d differs from reference", frame)
		}
		// Callers receive a value, not an alias into the cache.
		actual[0] = 0
		if a.background() != expected {
			t.Fatalf("frame %d cache was mutated", frame)
		}
		a.step()
	}
}
