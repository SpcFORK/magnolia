package main

import "testing"

func TestShaderRasterReferenceParity(t *testing.T) {
	const src = `
s := import('std')
sh := import('gui-shader')
raster := import('gui-shader-raster')
fn reference(shader, width, height, time) {
 buf := sh.createBuffer(width, height)
 sh.renderShaderToBufferAtTime(buf, shader, time)
 result := []
 bad := { value: false }
 s.range(height) |> s.each(fn(y) s.range(width) |> s.each(fn(x) {
  c := sh.getPixel(buf, x, y)
  if type(c) != :int | c < 0 | c > 16777215 {
   true -> bad.value <- true
   _ -> result << (4278190080 + sh.colorR(c) * 65536 + sh.colorG(c) * 256 + sh.colorB(c))
  }
 }))
 if bad.value { true -> { type: :error }, _ -> { type: :ok, pixels: result } }
}
fn sameList(a, b) len(a) = len(b) & s.every(s.range(len(a)), fn(i) a.(i) = b.(i))
fn makeShader(res, mode, trace) {
 { resolution: res, uniforms: { extra: 5 }, fragment: fn(x, y, w, h, time, uniforms) {
  trace << (x + y * w)
  if true {
   mode = 1 & x = 0 & y = 0 -> -1
   mode = 2 & x = 0 & y = 0 -> 16777216
   mode = 3 & x = 0 & y = 0 -> 'bad'
   mode = 4 & x = 0 & y = 0 -> 1.5
   (x + y) % 3 = 0 -> ?
   _ -> (x * 17) | ((y * 29) << 8) | ((int(time) + uniforms.extra) << 16)
  }
 } }
}
cases := [{w: 1, h: 1, res: 1}, {w: 5, h: 3, res: 2}, {w: 7, h: 4, res: 3}, {w: 3, h: 2, res: 8}]
ok := s.every(cases, fn(c) s.every([0, 1, 2, 3, 4], fn(mode) {
 traceA := []
 traceB := []
 actual := raster.bake(makeShader(c.res, mode, traceA), c.w, c.h, 7)
 expected := reference(makeShader(c.res, mode, traceB), c.w, c.h, 7)
 actual.type = expected.type & sameList(traceA, traceB) &
  if actual.type = :ok { true -> sameList(actual.pixels, expected.pixels), _ -> true }
}))
[ok, raster.bake({}, 1, 1, 0).type = :error, raster.bake({}, 0, 1, 0).type = :error]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestGUIPixelValidationAndPlanning(t *testing.T) {
	const src = `
s := import('std')
p := import('gui-pixels')
g := import('GUI')
colors := [4278190080, 4278190080, 4294901760, 4294901760, 4278190080, 4278190080]
valid := p.check(0, 0, 3, 2, colors, 3, 2)
runs := p.runs(3, 2, colors)
plan := p._planRuns(3, 2, colors)
same := len(runs.value) = len(plan.value) & s.every(s.range(len(runs.value)), fn(i) {
 a := runs.value.(i)
 b := plan.value.(i)
 a.x = b.x & a.y = b.y & a.width = b.width & a.argb = b.argb
})
w := { type: :ok, backend: :windows, width: 3, height: 2 }
[valid.type = :ok, same, len(runs.value) = 4,
 p.check(0, 0, 3, 2, [0, 4278190080, 4278190080, 4278190080, 4278190080, 4278190080], 3, 2).type = :error,
 p.check(0, 0, 3, 2, [4278190080, 4278190080, 4278190080, 4278190080, 4278190080, 'bad'], 3, 2).type = :error,
 p.runs(3, 2, [4278190080]).type = :error,
 g.drawPackedImageData(w, 1, 0, 3, 2, colors).type = :error,
 g.drawPackedImageData(w, 0, 0, 3, 2, [4278190080]).type = :error]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestWinCallStatusMissingResult(t *testing.T) {
	const src = `
w := import('windows')
[
 w.callOk?({ type: :ok }), w.callOk?({ type: :success }),
 w.callOk?({ type: :error, r1: 1 }), !w.callOk?({ type: :error, r1: 0 }),
 !w.callOk?({ type: :error }), !w.callOk?({ type: :error, r1: 'bad' }),
 !w.callOk?({ type: :other, r1: 1 }), !w.callOk?(?)
]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestFakeWindowsPackedImageOffWindows(t *testing.T) {
	const src = `
info := ___runtime_sys_info()
if info.os = 'windows' { true -> true, _ -> {
 gui := import('GUI')
 win := { type: :ok, backend: :windows, width: 1, height: 1, hwnd: 0, frameHdc: 0 }
 gui.drawPackedImageData(win, 0, 0, 1, 1, [4278190080]).type = :error
} }`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "true" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestGUIPixelMaximumBound(t *testing.T) {
	const src = `
s := import('std')
p := import('gui-pixels')
xs := s.range(81920) |> s.map(fn(_) 4278190080)
ok := p.check(0, 0, 320, 256, xs, 320, 256).type = :ok
xs.(81919) <- 'bad'
[ok, p.check(0, 0, 320, 256, xs, 320, 256).type = :error,
 p.check(0, 0, 321, 256, xs, 321, 256).type = :error]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestShaderBufferFillReference(t *testing.T) {
	const src = `
s := import('std')
sh := import('gui-shader')
m := import('gui-shader-math')
fn reference(buf, x, y, step, color) {
 endX := m.min2(x + step, buf.width)
 endY := m.min2(y + step, buf.height)
 fn row(py) if py < endY -> {
  fn col(px) if px < endX -> { sh.setPixel(buf, px, py, color), col(px + 1) }
  col(x)
  row(py + 1)
 }
 row(y)
}
coords := [-2, -1, 0, 1, 3, 4, 5]
steps := [-1, 0, 1, 2, 4, 8]
ok := s.every(coords, fn(x) s.every(coords, fn(y) s.every(steps, fn(step) {
 a := sh.createBuffer(4, 3)
 b := sh.createBuffer(4, 3)
 sh.clearBuffer(a, 99)
 sh.clearBuffer(b, 99)
 reference(a, x, y, step, 0)
 sh._fillBufferCell(b, x, y, step, 0)
 a.data == b.data
})))
a := sh.createBuffer(0, 0)
sh._fillBufferCell(a, 0, 0, 4, 1)
[ok, len(keys(a.data)) = 0]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestShaderNoiseReferenceParity(t *testing.T) {
	const src = `
s := import('std')
n := import('gui-shader-noise')
m := import('gui-shader-math')
fn reference(x, y) {
 ix := int(x - m.fract(x))
 iy := int(y - m.fract(y))
 fx := m.fract(x)
 fy := m.fract(y)
 ux := fx * fx * (3.0 - 2.0 * fx)
 uy := fy * fy * (3.0 - 2.0 * fy)
 n00 := n.hash2(float(ix), float(iy))
 n10 := n.hash2(float(ix + 1), float(iy))
 n01 := n.hash2(float(ix), float(iy + 1))
 n11 := n.hash2(float(ix + 1), float(iy + 1))
 m.lerpFloat(m.lerpFloat(n00, n10, ux), m.lerpFloat(n01, n11, ux), uy)
}
fn referenceFbm(x, y, octaves) {
 fn layer(i, total, amp, freq) if i >= octaves {
  true -> total
  _ -> layer(i + 1, total + amp * reference(x * freq, y * freq), amp * 0.5, freq * 2.0)
 }
 layer(0, 0.0, 0.5, 1.0)
}
coords := [-100.75, -2.0001, -2.0, -1.25, -0.0001, 0.0, 0.1, 1.0, 1.9999, 10000.5]
noiseOk := s.every(coords, fn(x) s.every(coords, fn(y) n.noise2D(x, y) = reference(x, y)))
fbmOk := s.every([-1, 0, 1, 4, 7], fn(oct) s.every([-2.25, 0.0, 1.75], fn(x) s.every([-1.5, 0.0, 2.25], fn(y) n.fbm(x, y, oct) = referenceFbm(x, y, oct))))
[noiseOk, fbmOk]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestGUIRenderBufferReferenceParity(t *testing.T) {
	const src = `
s := import('std')
sh := import('gui-shader')
draw := import('gui-draw')
fn reference(window, buf, ox, oy) {
 fn row(y) if y < buf.height -> {
  fn col(x, start, width, color) if x >= buf.width {
   true -> if width > 0 -> draw.fillRect(window, ox + start, oy + y, width, 1, color, ?, ?, true)
   _ -> {
    c := sh.getPixel(buf, x, y)
    if c = color { true -> col(x + 1, start, width + 1, color), _ -> {
     if width > 0 -> draw.fillRect(window, ox + start, oy + y, width, 1, color, ?, ?, true)
     col(x + 1, x, 1, c)
    } }
   }
  }
  col(0, 0, 0, 0)
  row(y + 1)
 }
 row(0)
}
cases := [{w: 0, h: 0}, {w: 1, h: 1}, {w: 7, h: 4}, {w: 15, h: 3}]
ok := s.every(cases, fn(c) s.every([0, 1, 2], fn(mode) {
 buf := sh.createBuffer(c.w, c.h)
 s.range(c.h) |> s.each(fn(y) s.range(c.w) |> s.each(fn(x) {
  if (x + y) % 4 != 0 -> sh.setPixel(buf, x, y, if mode = 0 { true -> 0, _ -> (x + mode * y) % 3 })
 }))
 a := { type: :ok, backend: :web, messages: [] }
 b := { type: :ok, backend: :web, messages: [] }
 reference(a, buf, 3, 7)
 sh.renderBuffer(b, buf, 3, 7)
 a.messages == b.messages
}))
ok`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "true" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestGUIPixelRunAndDIBReferenceParity(t *testing.T) {
	const src = `
s := import('std')
p := import('gui-pixels')
image := import('gui-image')
fn reference(width, height, pixels) {
 rows := []
 s.range(height) |> s.each(fn(y) {
  start := 0
  color := pixels.(y * width)
  s.range(width) |> s.each(fn(x) {
   next := pixels.(y * width + x)
   if next != color -> {
    rows << { x: start, y: y, width: x - start, argb: color }
    start <- x
    color <- next
   }
  })
  rows << { x: start, y: y, width: width - start, argb: color }
 })
 rows
}
cases := [{w: 1, h: 1}, {w: 1, h: 4}, {w: 9, h: 1}, {w: 11, h: 7}]
s.every(cases, fn(c) s.every([0, 1, 2, 3], fn(mode) {
 colors := []
 bytes := []
 s.range(c.h) |> s.each(fn(y) s.range(c.w) |> s.each(fn(x) {
  color := 4278190080 + if mode = 0 { true -> 0, _ -> ((x * mode + y) % 5) * 1118481 }
  colors << color
  bytes << (color & 255)
  bytes << ((color >> 8) & 255)
  bytes << ((color >> 16) & 255)
  bytes << 0
 }))
 expected := reference(c.w, c.h, colors)
 actual := p.runs(c.w, c.h, colors)
 dib := image._dibData(c.w, colors)
 actual.type = :ok & actual.value == expected & dib.runs = len(expected) & dib.pixels = bits(bytes)
}))`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "true" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestGUIShaderWebGLContextProgramReuse(t *testing.T) {
	const src = `
web := import('gui-web')
sh := import('gui-shader')
a := web.createWindowState('a', 10, 10, 16, false, {})
b := web.createWindowState('b', 10, 10, 16, false, {})
s1 := sh.Shader(?, { glslSource: 'fragment one' })
s2 := sh.Shader(?, { glslSource: 'fragment two' })
sh.render(a, s1, 0, 0, 10, 10)
program1 := a.webgl.activeProgram
sh.render(a, s2, 0, 0, 10, 10)
program2 := a.webgl.activeProgram
sh.render(a, s1, 0, 0, 10, 10)
restored := a.webgl.activeProgram = program1 & program1 != program2 & len(a.webgl.programs) = 2
sh.render(b, s1, 0, 0, 10, 10)
separate := len(b.webgl.programs) = 1 & b.webgl.activeProgram.fragment.source = 'fragment one'
sh.render(b, s1, 0, 0, 10, 10)
reused := len(b.webgl.programs) = 1
s1.glslSource <- 'updated fragment'
sh.render(a, s1, 0, 0, 10, 10)
updated := len(a.webgl.programs) = 3 & a.webgl.activeProgram.fragment.source = 'updated fragment'
// An external program change must not leave the cached program unbound.
web.webglUseProgram(a, program2)
sh.render(a, s1, 0, 0, 10, 10)
rebound := a.webgl.activeProgram.fragment.source = 'updated fragment' & len(a.webgl.programs) = 3
sh.destroyAll()
[restored, separate, reused, updated, rebound]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestGUIPixelMaximumRunPlanning(t *testing.T) {
	const src = `
s := import('std')
p := import('gui-pixels')
xs := s.range(81920) |> s.map(fn(i) 4278190080 + i % 2)
r := p.runs(4096, 20, xs)
[r.type = :ok, len(r.value) = 81920, r.value.0.width = 1,
 r.value.81919.x = 4095, r.value.81919.y = 19]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
