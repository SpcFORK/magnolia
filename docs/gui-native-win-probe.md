# Win32 Backend Probe (gui-native-win-probe)

## Overview

`gui-native-win-probe` checks DLL entry points for Windows presenter
candidates and caches the results. A successful probe is not proof that device
initialization or frame presentation will work. Vulkan is not selected on
32-bit Windows because the current FFI does not cover its full ABI.

## Import

```oak
probe := import('gui-native-win-probe')
{ probe2DGraphicsStack: probe2DGraphicsStack, probe2DGdiOnly: probe2DGdiOnly, probeTimings: probeTimings } := import('gui-native-win-probe')
```

## Functions

### `probe2DGraphicsStack()`

Returns the cached per-backend DLL probe set (`opengl`, `vulkan`, `d3d11`,
`ddraw`, and `d3d9`). `select2DLayer` applies the requested preference to that
set. `auto` prefers OpenGL, D3D11, DirectDraw and GDI; setting `vulkanAuto: true`
tries Vulkan first. Actual initialization and frame presentation are separate.

### `probe2DGdiOnly()`

Returns a GDI-only probe result without loading any GPU DLL. Use this when the caller has explicitly set `layer2D = 'gdi'` to skip all probe overhead.

```oak
result := probe2DGdiOnly()
// => per-backend probe records; GPU candidates are pending
```

### `getProbeTimings()`

Returns an object with the wall-clock time in seconds spent on each individual DLL probe:

```oak
{
    ddraw:  float   // time spent probing DirectDraw
    d3d9:   float   // time spent probing Direct3D 9
    opengl: float   // time spent probing OpenGL
    vulkan: float   // time spent probing Vulkan
}
```

```oak
t := getProbeTimings()
printf('vulkan probe: {{0}}s', t.vulkan)
```
