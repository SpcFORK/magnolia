package main

import "testing"

func TestGUIRendererSelectionPolicy(t *testing.T) {
	const src = `
p := import('gui-native-win-probe')
yes := { available: true }
no := { available: false }
[
 p.select2DLayer({}, yes, yes, yes, yes) = :opengl,
 p.select2DLayer({ vulkanAuto: true }, yes, yes, yes, yes) = :vulkan,
 p.select2DLayer({ layer2D: 'vulkan' }, yes, yes, yes, yes) = :vulkan,
 p.select2DLayer({ layer2D: :vulkan }, yes, yes, no, yes) = :opengl,
 p.select2DLayer({ layer2D: 'vulkan' }, no, yes, no, yes) = :d3d11,
 p.select2DLayer({ layer2D: :opengl }, no, yes, yes, yes) = :d3d11,
 p.select2DLayer({ layer2D: 'd3d11' }, yes, yes, yes, no) = :ddraw,
 p.select2DLayer({ layer2d: :ddraw }, yes, no, yes, yes) = :gdi,
 p.select2DLayer({ layer2D: :gdi }, yes, yes, yes, yes) = :gdi,
 p.select2DLayer({}, no, yes, yes, no) = :ddraw,
 p.select2DLayer({}, no, no, yes, no) = :gdi,
 p.select2DLayer({ vulkanAuto: true }, no, no, yes, no) = :vulkan
]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestGUIRendererDispatchAndFallback(t *testing.T) {
	const src = `
p := import('gui-present-policy')
s := import('std')
trace := []
failed := { value: false }
deps := {
 vulkan: fn(_) { trace << :vulkan, { presented: !failed.value } }
 opengl: fn(_) { trace << :opengl, { presented: !failed.value } }
 d3d11: fn(_) { trace << :d3d11, { presented: !failed.value } }
 ddraw: fn(_) { trace << :ddraw, { presented: !failed.value } }
 gdi: fn(_) { trace << :gdi, { presented: true } }
}
backends := [:vulkan, :opengl, :d3d11, :ddraw, :gdi]
ok := s.every(backends, fn(b) {
 w := { presenterBackend: b, layers: { twoD: { selected: b, staged: { requested: b, active: false } } } }
 trace <- []
 result := p.present(w, deps)
 result.presented & len(trace) = 1 & trace.0 = b & w.lastPresentedBackend = b & w.layers.twoD.staged.active
})
w := { presenterBackend: :vulkan, layers: { twoD: { selected: :vulkan, staged: { requested: :vulkan, active: true } } } }
trace <- []
failed.value <- true
r := p.present(w, deps)
fallback := r.presented & trace == [:vulkan, :gdi] & w.presenterBackend = :gdi & w.layers.twoD.selected = :gdi & w.lastPresentedBackend = :gdi & w.layers.twoD.fallback.from = :vulkan & !w.layers.twoD.staged.active
trace <- []
p.present(w, deps)
noRetry := trace == [:gdi]
bad := { presenterBackend: :gdi, layers: { twoD: {} } }
r2 := p.present(bad, { gdi: fn(_) { presented: false, error: 'display lost' } })
[ok, fallback, noRetry, !r2.presented, bad.lastPresentedBackend = :none]
`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestGUIRendererStatusIsHonestAcrossPlatforms(t *testing.T) {
	const src = `
r := import('gui-render-status')
linux := { type: :ok, backend: :linux }
web := { type: :ok, backend: :web }
win := { type: :ok, backend: :windows, presenterBackend: :vulkan, layers: { twoD: { requested: 'vulkan', selected: :vulkan } } }
r.attach(linux, { layer2D: 'vulkan' })
r.attach(web, { layer2D: 'webgl' })
a := r.info(linux)
b := r.info(web)
c := r.info(win)
win.lastPresentedBackend <- :opengl
d := r.info(win)
[a.selected = :x11, a.fallback.from = :vulkan, a.status = :x11_unconfirmed,
 b.selected = :web_commands, b.status = :host_unconfirmed, b.lastPresented = ?, b.fallback.from = :webgl,
 c.status = :pending, c.lastPresented = ?, d.status = :presented, d.lastPresented = :opengl,
 r.info(?).type = :error]`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "[true, true, true, true, true, true, true, true, true, true, true, true]" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}

func TestGUIRendererNativeCallGuards(t *testing.T) {
	// Isolate the independent module imports so a slow Windows runner gives
	// each probe its own bounded budget and identifies the failing module.
	cases := []struct{ name, source, want string }{
		{"opengl", `
 gl := import('gui-native-win-opengl')
 [!gl._glValidProc(0), !gl._glValidProc(1), !gl._glValidProc(2), !gl._glValidProc(3),
  !gl._glValidProc(4294967295), !gl._glValidProc(-1), gl._glValidProc(4096)]`,
			"[true, true, true, true, true, true, true]"},
		{"vulkan", `
 vk := import('gui-native-win-vulkan-constants')
 [vk._vkCallOk?({ type: :ok, r1: 0 }), vk._vkCallOk?({ type: :error, r1: 0, errno: 123 }),
  !vk._vkCallOk?({ type: :error, error: 'unresolved' }), !vk._vkCallOk?({ type: :error, errno: 0, r1: 0 }), !vk._vkCallOk?({ type: :ok, r1: 2 })]`,
			"[true, true, true, true, true]"},
		{"d3d11", `
 dx := import('gui-native-win-d3d11')
 [dx._hrSuccess({ type: :error, errno: 123, r1: 0 }), !dx._hrSuccess({ type: :error, errno: 0, r1: 0 }), !dx._hrSuccess({ type: :ok, r1: 1 })]`,
			"[true, true, true]"},
		{"backbuffer", `
 frame := import('gui-native-win-frame')
 frame.readBackbuffer({ frameHdc: 0, frameTargetHdc: 0, frameBitmap: 0, framePrevBitmap: 0, frameWidth: 1, frameHeight: 1 }, 1, 1, 0, 0).type = :error`,
			"true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, bc := range []bool{false, true} {
				if got := evalInstaller(t, tc.source, bc).String(); got != tc.want {
					t.Fatalf("bytecode=%v: %s", bc, got)
				}
			}
		})
	}
}

func TestGUIRendererInitializationFailureFallsBack(t *testing.T) {
	const src = `
n := import('gui-native-win')
s := import('std')
fn make(backend) { presenterBackend: backend, layers: { twoD: {
 selected: backend, init: { type: :error, error: 'device failed' },
 opengl: { available: false }, vulkan: { available: true },
 d3d11: { available: false }, ddraw: { available: false }
} } }
s.every([:vulkan, :opengl, :d3d11], fn(backend) {
 w := make(backend)
 if backend = :vulkan -> n._handleVulkan2DInit(w)
 if backend = :opengl -> n._handleOpenGL2DInit(w)
 if backend = :d3d11 -> n._handleD3d11Init(w)
 w.presenterBackend = :gdi & w.layers.twoD.selected = :gdi &
 w.layers.twoD.fallback.from = backend & w.layers.twoD.fallback.to = :gdi &
 w.layers.twoD.init.type = :skipped & !w.layers.twoD.staged.active
})`
	for _, bc := range []bool{false, true} {
		if got := evalInstaller(t, src, bc).String(); got != "true" {
			t.Fatalf("bytecode=%v: %s", bc, got)
		}
	}
}
