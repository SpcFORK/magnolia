# Headless retained UI simulator (`ui-sim`)

`ui-sim` advances the retained UI with a virtual frame counter and records
DrawList hashes. It is useful for reproducible layout/state regressions, not
as a native window, browser renderer, input-device test or pixel comparison.

```oak
sim := import('ui-sim')
ui := import('ui-sdk')
surface := import('ui-surface')
trace := sim.runScenario({
    width: 320, height: 180, hz: 60, frames: 3
    setup: fn(app, host) ui.Text(app, surface.ROOT_ID, 'Ready', 'text-base')
})
print(string(trace.finalHash))
```

`createSim({app?, width?, height?, hz?})` creates a host. The supported rates
are positive integer divisors of 60 up to 60; invalid values fall back to 60.
`virtualNow(sim)` is virtual seconds. `after(sim, seconds, callback)` schedules
callbacks by frame; `queueEffect` records frame-boundary effects and
`setButtons` sets held input state. `step` delivers effects, fires due timers,
advances the fixed-timestep core, and returns a DrawList/hash. `run` repeats
steps; `runScenario` can set up a tree and apply scripted events. Script entries
support `at`, `press`, `release`, `click`, and `action` as implemented in source.
Click changes focus/active IDs after a hit test; it is not a full event system.

`assertGolden` compares the final hash and `assertTraceEqual` compares frame
hashes. These do not verify displayed pixels. See
[samples/ui-surface-demo.oak](../samples/ui-surface-demo.oak) and
[test/ui-surface.test.oak](../test/ui-surface.test.oak) for examples.
