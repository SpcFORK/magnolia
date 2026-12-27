package main

import "math"

// bootstrapAmbient is the download screen's software fragment shader. The
// bootstrapper runs before Magnolia is available and needs no GPU driver.
// Keep its equations and 100 ms clock in sync with installer-view.oak.
const ambientWidth, ambientHeight = 36, 20

type bootstrapAmbient struct {
	t                float64
	backgroundTime   float64
	backgroundValid  bool
	backgroundPixels [ambientWidth * ambientHeight * 4]byte
}

func newBootstrapAmbient() *bootstrapAmbient {
	a := &bootstrapAmbient{}
	for i := 0; i < 12; i++ {
		a.step()
	}
	return a
}
func (a *bootstrapAmbient) step() { a.t += 0.1 }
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
	for y := 0; y < ambientHeight; y++ {
		for x := 0; x < ambientWidth; x++ {
			i := (y*ambientWidth + x) * 4
			if x <= 21 {
				out[i], out[i+1], out[i+2] = 246, 249, 249
				continue
			}
			blend := clampFloat((float64(x*20)-420)/160, 0, 1)
			wave := (math.Sin(float64(x)*.12+float64(y)*.14+a.t*.45) + 1) * .5
			r := 249 - int(blend*(14+2*wave))
			g := 249 - int(blend*(7+2*wave))
			b := 246 - int(blend*(9+2*wave))
			out[i], out[i+1], out[i+2] = byte(b), byte(g), byte(r)
		}
	}
	a.backgroundPixels, a.backgroundTime, a.backgroundValid = out, a.t, true
	return out
}

func contourY(row, x int, t float64) int {
	return int(float64(row*42-30) + 22*math.Sin(float64(x-490)/86+t*.45+float64(row)*.23))
}
