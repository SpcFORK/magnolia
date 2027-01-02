package main

import (
	"hash/crc32"
	"math"
	"testing"
)

func TestBootstrapAmbientDeterministicAndLoop(t *testing.T) {
	a, b := newBootstrapAmbient(), newBootstrapAmbient()
	first := a.background()
	if first != b.background() || first[0] != 253 || first[1] != 250 || first[2] != 248 {
		t.Fatal("unexpected initial shader")
	}
	for i := 0; i < 12; i++ {
		a.step()
	}
	next := a.background()
	if got := crc32.ChecksumIEEE(next[:]); got != 0x976110cb {
		t.Fatalf("12 steps: %08x", got)
	}
	for i := 0; i < 100; i++ {
		a.step()
	}
	next = a.background()
	if got := crc32.ChecksumIEEE(next[:]); got != 0x60999743 {
		t.Fatalf("112 steps: %08x", got)
	}
	if first == next {
		t.Fatal("shader did not animate")
	}
	for i := 112; i < ambientLoopFrames; i++ {
		a.step()
	}
	if a.background() != first || a.t != 0 {
		t.Fatal("shader does not loop seamlessly")
	}
	if contourY(5, 550, 0) != contourY(5, 550, a.t) {
		t.Fatal("contours do not loop")
	}
	if contourY(5, 550, 0) == contourY(5, 550, 1.2) {
		t.Fatal("contours did not move")
	}
}

// Independent scalar reference across an entire loop, including cache reuse.
func TestBootstrapBackgroundOptimizedParity(t *testing.T) {
	a := newBootstrapAmbient()
	for frame := 0; frame < ambientLoopFrames; frame++ {
		tphase := float64(frame) * 2 * math.Pi / ambientLoopFrames
		var expected [ambientWidth * ambientHeight * 4]byte
		for y := 0; y < ambientHeight; y++ {
			for x := 0; x < ambientWidth; x++ {
				dx := float64(x)/ambientWidth - (.70 + .12*math.Sin(tphase))
				dy := float64(y)/ambientHeight - (.43 + .15*math.Cos(tphase))
				ex := float64(x)/ambientWidth - (.68 + .15*math.Cos(tphase))
				ey := float64(y)/ambientHeight - (.65 + .12*math.Sin(tphase))
				p := math.Max(0, math.Min(1, 1-7*dx*dx-4*dy*dy))
				p *= p
				q := math.Max(0, math.Min(1, 1-9*ex*ex-5*ey*ey))
				q *= q
				i := (y*ambientWidth + x) * 4
				expected[i] = byte(253 - int(3*p+8*q))
				expected[i+1] = byte(250 - int(12*p+20*q))
				expected[i+2] = byte(248 - int(18*p+6*q))
			}
		}
		actual := a.background()
		if actual != expected || a.background() != expected {
			t.Fatalf("frame %d differs", frame)
		}
		actual[0] = 0
		if a.background() != expected {
			t.Fatal("cache mutated")
		}
		a.step()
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
