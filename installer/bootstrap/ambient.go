package main

import "math"

// bootstrapAmbient is a small, self-contained CPU particle field for the
// download screen. The runtime is not available until download completes.
// It follows the same palette, dimensions and fixed step as ambient-flow.oak;
// it is software rendering, not a GPU shader.
const ambientWidth, ambientHeight = 72, 40

type ambientPixel struct{ r, g, b float64 }
type ambientParticle struct {
	x, y, oldX, oldY, vx, vy, phase, age, life float64
	color                                      ambientPixel
}
type bootstrapAmbient struct {
	t         float64
	phase     float64
	particles []ambientParticle
	pixels    [ambientWidth * ambientHeight]ambientPixel
}

func newBootstrapAmbient() *bootstrapAmbient {
	a := &bootstrapAmbient{phase: float64(712021%997) / 997}
	for i := 0; i < 12; i++ {
		a.step()
	}
	return a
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

func (a *bootstrapAmbient) step() {
	const dt = 0.1
	a.t += dt
	palette := [...]ambientPixel{{.30, .55, .95}, {.62, .32, .86}, {.87, .28, .53}, {.80, .56, .25}, {.28, .72, .55}, {.25, .65, .79}}
	for i := 0; i < 6; i++ {
		k := float64(i)
		for layer := 0; layer < 2; layer++ {
			l := float64(layer)
			angle := k*2*math.Pi/6 + .55*math.Sin(a.t*.52+k*.91+a.phase) + l*.11*math.Sin(a.t*1.3+k)
			speed := .21 + .045*(1+math.Sin(a.t*.8+k*1.7))
			x := .59 + .08*math.Sin(a.t*.23+a.phase) + l*.003
			y := .50 + .07*math.Cos(a.t*.19+a.phase) - l*.003
			a.particles = append(a.particles, ambientParticle{x: x, y: y, oldX: x, oldY: y, vx: math.Cos(angle) * speed, vy: math.Sin(angle) * speed, phase: k * 1.13, life: 2.8 + .3*math.Sin(k*1.9), color: palette[i]})
		}
	}
	active := a.particles[:0]
	for _, p := range a.particles {
		p.age += dt
		if p.age >= p.life || p.x <= -.3 || p.x >= 1.3 || p.y <= -.3 || p.y >= 1.3 {
			continue
		}
		p.oldX, p.oldY = p.x, p.y
		p.vx += .075 * math.Sin(p.y*4+a.t*.55+p.phase) * dt
		p.vy += .075 * math.Cos(p.x*4-a.t*.42+p.phase) * dt
		p.x += p.vx * dt
		p.y += p.vy * dt
		active = append(active, p)
	}
	a.particles = active
	for i := range a.pixels {
		a.pixels[i].r *= .895
		a.pixels[i].g *= .895
		a.pixels[i].b *= .895
	}
	for _, p := range a.particles {
		opacity := .13 * clampFloat(1-p.age/p.life, 0, 1)
		a.splat((p.oldX+p.x)*.5, (p.oldY+p.y)*.5, p.color, opacity)
		a.splat(p.x, p.y, p.color, opacity)
	}
}

func (a *bootstrapAmbient) splat(x, y float64, color ambientPixel, opacity float64) {
	if x < 0 || y < 0 || x >= 1 || y >= 1 {
		return
	}
	px, py := int(x*ambientWidth), int(y*ambientHeight)
	add := func(x, y int, weight float64) {
		if x < 0 || y < 0 || x >= ambientWidth || y >= ambientHeight {
			return
		}
		c := &a.pixels[y*ambientWidth+x]
		c.r = clampFloat(c.r+color.r*weight, 0, 1)
		c.g = clampFloat(c.g+color.g*weight, 0, 1)
		c.b = clampFloat(c.b+color.b*weight, 0, 1)
	}
	add(px, py, opacity)
	add(px-1, py, opacity*.25)
	add(px+1, py, opacity*.25)
	add(px, py-1, opacity*.25)
	add(px, py+1, opacity*.25)
}

// DIBs use top-down BGRX bytes; dim the field beneath the text.
func (a *bootstrapAmbient) background() [ambientWidth * ambientHeight * 4]byte {
	var out [ambientWidth * ambientHeight * 4]byte
	for y := 0; y < ambientHeight; y++ {
		for x := 0; x < ambientWidth; x++ {
			c := a.pixels[y*ambientWidth+x]
			gain := 255 * (.16 + .44*clampFloat((float64(x*10)-464)/160, 0, 1))
			i := (y*ambientWidth + x) * 4
			out[i], out[i+1], out[i+2] = byte(22+int(c.b*gain)/4*4), byte(19+int(c.g*gain)/4*4), byte(18+int(c.r*gain)/4*4)
		}
	}
	return out
}
