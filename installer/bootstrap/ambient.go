package main

import "math"

// The same 12-second, 20 Hz software shader used by installer-view.oak.
const ambientWidth, ambientHeight = 36, 20
const ambientLoopFrames = 240

type bootstrapAmbient struct {
	frame            int
	t                float64
	backgroundTime   float64
	backgroundValid  bool
	backgroundPixels [ambientWidth * ambientHeight * 4]byte
}

func newBootstrapAmbient() *bootstrapAmbient { return &bootstrapAmbient{} }
func (a *bootstrapAmbient) step() {
	a.frame = (a.frame + 1) % ambientLoopFrames
	a.t = float64(a.frame) * (2 * math.Pi) / ambientLoopFrames
}
func clampFloat(v, low, high float64) float64 {
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}
func (a *bootstrapAmbient) background() [ambientWidth * ambientHeight * 4]byte {
	if a.backgroundValid && a.backgroundTime == a.t {
		return a.backgroundPixels
	}
	var out [ambientWidth * ambientHeight * 4]byte
	ax, ay := .70+.12*math.Sin(a.t), .43+.15*math.Cos(a.t)
	bx, by := .68+.15*math.Cos(a.t), .65+.12*math.Sin(a.t)
	for y := 0; y < ambientHeight; y++ {
		for x := 0; x < ambientWidth; x++ {
			u, v := float64(x)/ambientWidth, float64(y)/ambientHeight
			dx, dy, ex, ey := u-ax, v-ay, u-bx, v-by
			p := clampFloat(1-dx*dx*7-dy*dy*4, 0, 1)
			p *= p
			q := clampFloat(1-ex*ex*9-ey*ey*5, 0, 1)
			q *= q
			i := (y*ambientWidth + x) * 4
			out[i], out[i+1], out[i+2] = byte(29+int(103*p+92*q)), byte(18+int(72*p+22*q)), byte(14+int(16*p+64*q))
		}
	}
	a.backgroundPixels, a.backgroundTime, a.backgroundValid = out, a.t, true
	return out
}
func contourY(row, x int, t float64) int {
	return int(float64(row*42-30) + 22*math.Sin(float64(x-490)/86+t+float64(row)*.23))
}
