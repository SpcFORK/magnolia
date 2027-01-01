# Fixed-step simulation time accounting

`simulation-clock` is a small, portable calculation for an application-owned
update loop. It does not read wall time, schedule work, run callbacks or present
frames, and it does not provide a physics engine or guarantee deterministic
simulation. It has no implicit connection to `GUI` or `app-core`.

```oak
clock := import('simulation-clock')
state := clock.create(16667, 4) // integer microseconds; at most four steps/frame
// The host supplies nonnegative integer elapsedUs with a chosen pause policy.
next := clock.advance(state, elapsedUs)
if next.type = :ok -> {
    // Run next.steps updates, each using next.stepUs microseconds.
    // Record next.droppedSteps if the application needs to report lost time.
    state <- next
}
```

`create(stepUs, maxSteps)` accepts integer `stepUs` in 1..1,000,000 and
`maxSteps` in 1..256. `advance(state, elapsedUs)` accepts integer elapsed time
in 0..1,000,000,000 microseconds, validates the state again because Oak
objects are mutable, and returns `:error` for invalid input. Errors do not
modify the state. The resulting `:ok` object is a **new** state containing
`stepUs`, `maxSteps`, `remainderUs`, `steps` and `droppedSteps`.

With `total = previous.remainderUs + elapsedUs`, complete due steps are
`floor(total / stepUs)`. Run at most `maxSteps`; excess complete steps are
dropped, not carried into the next frame. The fractional remainder is retained:
`total = (steps + droppedSteps) * stepUs + remainderUs`, with
`0 <= remainderUs < stepUs`. A long pause over the maximum input must be handled
explicitly by the caller (for example reset or choose a bounded elapsed value).
For interpolation, a renderer can use `remainderUs / stepUs`; this fraction is
not simulation state. Integer microseconds cannot represent every frame period
exactly: 16667 µs is an approximation, not exact 60 Hz. Type checks use each
backend's runtime `:int` representation. In particular JS cannot distinguish
an integral-valued float such as `1.0` from an integer, while tree/bytecode can;
pass integers portably and do not rely on integral-float rejection across all
backends.

The caller owns timing, update ordering, input snapshots, state mutation,
exception handling, reporting drops and threading. Do not treat elapsed wall
time or the visible dropped count as a replay log. Record ordered inputs,
configuration and application state as needed. Different frame partitions can
produce different executed step counts when a catch-up cap drops work.

`test/conformance/simulation_clock.oak` checks representative cases across
supported generated backends, and `test/simulation-clock.integration.oak`
checks 5,580 bounded state combinations and ownership in native tree and
bytecode execution via `test/go/simulation_clock_test.go`. See
`magnolia-engine-capability-roadmap.md` for the broader proposed requirements.
