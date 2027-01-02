# Magnolia as a language for engine-scale applications

## Question and scope

Unreal Engine 2 and 3 are engine/tool ecosystems, not programming languages.
There is no useful single "language feature" that makes Magnolia equivalent to
one. Magnolia can aim to **host, implement and script** applications in the
same broad class: real-time 3D scenes, animation, audio, interactive UI,
networked gameplay and authoring tools. That requires a precise portable
language/runtime *and* libraries, hosts, asset tooling and production tests.
This document proposes requirements; it is not a conformance claim or a promise
that Unreal projects or proprietary assets will run. Define a specific target
game, feature set, platform, quality level and reference version before making
any parity claim. No Unreal benchmark or compatibility test was run here.

## Where Magnolia starts

- The existing language has functions, mutable lists and objects, constructors,
  modules, dynamic dispatch and native interop; see `spec.md` and
  `spec/runtime-native.md`. Its syntax and existing behavior remain compatible.
  The native and Oak frontends are not fully interchangeable; see
  `frontend-unification.md`.
- `app`/`app-core` provide a bounded lifecycle and synchronous scoped ownership;
  `ui-core`, `gui-2d`, `gui-mesh`, `gui-3dmath`, `gui-raster`, shader modules,
  audio modules, workers and asset helpers are building blocks, not a complete
  engine. `app-core.md`, `gui-2d-3d-pipeline-plan.md`,
  `shader-integration-roadmap.md` and `rendering-performance-review.md` record
  their contracts and gaps.
- CPU reductions have corrected ordering and a bounded fast path, but GPU
  reductions are disabled; JIT and backend limitations are recorded in
  `kernel-optimization-review.md`. Generated C has known unsound function
  escape specialization cases. Indirect calls can invalidate global shadows
  and recursive return assumptions as well as direct parameter assumptions;
  `c_specialization_paths`, `c_specialization_globals` and
  `c_specialization_capture` record these divergences. Separately,
  `test/go-global-write-scan.integration.oak` shows nested writes can invalidate
  generated-C integer-global proofs even without indirect calls; its C output
  varied between builds and is not a fixed-output conformance oracle. The
  corresponding Go backend cases now pass after its scalar safety and
  computed-key scans were corrected. Go list-mirror admission also rejects
  tested alias escapes, nested writes, parameter shadows, builder captures and
  rebound builders; a safe named-builder case retains its mirror. The
  spelling-based `std` range/map mirror path is disabled pending proof of module
  binding identity.
  These are focused tests, not a general proof of Go optimizations.
  A guarded C boxed-fallback prototype passed earlier focused C cases but was
  reverted because dependent optimization proofs remain unverified; a headless
  mesh build using an earlier version timed out at 240 seconds. No general C
  fix or C 3D validation is claimed. Features exposed in a module or emitted
  code are not evidence of portable execution, GPU acceleration or engine parity.

## The specification and runtime needed

These are proposed engineering requirements, not new language syntax or
implemented guarantees:

1. **Portable semantic core.** Specify numeric overflow, floating-point and
   conversion behavior, equality, errors, module loading, object mutation and
   serialization across the tree, bytecode, JS, Go and C backends. Maintain a
   differential conformance corpus, including exceptional and boundary cases.
   Document intentionally unsupported capabilities and deviations. Resolve
   compiler correctness defects before building engine assumptions on them.
2. **Data and native boundaries.** Define fixed-layout typed buffers, alignment,
   endianness, bounds, ownership/borrowing, ABI versioning and lifetimes for
   vertices, transforms, audio and host interop. Validate lengths and conversions;
   do not expose dangling addresses as safe objects. Add optional typed or
   ahead-of-time paths only after specifying fallback and proving semantic
   equivalence; dynamic code remains usable. Measure allocation and cache costs.
3. **Deterministic simulation contract.** Separate fixed-step update from
   variable rendering, expose elapsed and dropped time, and specify input
   ordering and seeded randomness. A fixed step alone does not make physics,
   floating-point calculations, concurrency, or networking deterministic.
   Time must come from an explicit host clock with a documented pause/resume
   policy. Replay needs state snapshots, versioned events and checksums.
4. **Scheduling and lifecycle.** Specify cancellation, bounded queues, back
   pressure, error propagation, GUI-thread affinity and resource teardown.
   Parallel jobs need immutable snapshots or explicit synchronization; support
   headless/single-thread fallback. `app-core` is synchronous and not a security
   sandbox or a cross-thread resource manager.
5. **Stable host capabilities.** Define versioned interfaces for windows,
   input, audio, files, networking, timers and GPU resources, with capability
   discovery, failure/fallback, resize and device loss. Preserve untrusted data
   boundaries separately from trusted plugins; document which calls block.
6. **Diagnostics and production tooling.** Provide source maps, profiling,
   frame/stage and allocation counters, asset diagnostics, reproducible builds,
   packaging, crash reports and debugger support. A proposal is not complete
   until implemented and exercised on the named backends and platforms.

## Engine and tool layers needed on top

| Layer | Initial delivery | Required qualification before broader claims |
| --- | --- | --- |
| World and gameplay | Versioned scene/entity handles, transforms, ownership, fixed update and events | Save/load, deletion, stale handles, replay and large-world tests |
| 3D and materials | Mesh/texture resources, camera, depth, clipping, lighting and CPU reference | Actual GPU upload/presentation, device loss, transparent ordering and visual corpus |
| Animation and physics | Skeletal asset representation, playback and collision interfaces | Imported rigs, blending, collision response and reproducible workloads; a scalar animation helper is not skeletal animation |
| Audio and input | Host adapters, mixing/playback lifecycle and timestamped input | Real device tests, latency, focus and shutdown across hosts |
| Networking | Versioned messages, state authority and snapshots | Loss/reorder, security, prediction/reconciliation and real multi-host testing |
| Content and editor | Import/validate/cook versioned assets; inspect and edit a scene | Round trips, migration, incremental builds, licensing and accessible workflows |
| Delivery | Profiles, packaging, telemetry and platform capability matrix | Sustained representative scenes, memory budgets and p50/p95/p99 frame times on real targets |

Third-party physics, audio, image/font, graphics and asset libraries may be
integrated behind these contracts rather than reinvented. License, portability,
ABI and maintenance must be reviewed independently; no particular integration
is implied. Native GUI, web and GPU hosts require actual execution tests, not
just generated sources or cross-compilation.

## Ordered milestones and gates

0. **Truth and correctness:** baseline backend conformance and existing
   regressions, including the C specialization defect, mutable 3D bounds, near
   clipping and depth-order issues. Establish headless scene/image oracles.
1. **Clock and world foundation:** fixed-step time accounting, versioned scene
   and resource identity, explicit ownership, stable event order and headless
   replay. Gate on error, bounds, lifecycle and cross-backend tests; no hidden
   wall clock in simulation.
2. **Playable vertical slice:** a small scene with input, moving objects,
   camera, UI, audio and asset packaging. First qualify one real host; compare
   output and frame time against a pinned reference scene and target hardware.
3. **Production data path:** typed buffers and asset pipeline, animation and
   collision, asynchronous loading and safe resource lifecycle. Profile before
   selecting AOT/JIT/SIMD or parallel optimizations.
4. **Graphics and tools:** depth-tested 3D, materials, GPU host, device recovery
   and a scene editor. Add platforms independently with visual and lifecycle
   gates. Network and deployment features need their own vertical slices.

Each milestone must state shipped APIs, tests, unsupported cases, hardware and
measurements. The desired comparison is equivalent content and visual/physical
quality, not number of APIs or backend source generators.

## First implemented slice: fixed-step accounting

`simulation-clock` is an opt-in, pure data helper for step budgeting; see
`simulation-clock.md`. It does not run a game, scheduler, physics or renderer.
It makes integer elapsed time, catch-up caps, dropped steps and remainder
observable. This allows a host-owned loop to drive multiple fixed updates
without putting display cadence into game logic. Correct replay still requires
specified simulation, events, random source and numeric behavior.

`simulation-world` adds a bounded single-lane entity/position store with
non-reused module-instance-local handles, copied observations, deterministic
creation order and explicit disposal; see `simulation-world.md`. Headless
fixtures connect it to the clock, ordered input, `app-core` cleanup and a
recorded `gui-2d` command. This is a small vertical slice, not scene persistence,
an ECS, a real renderer or a complete playable application. Runtime number
representation differs on the JS backend for integral-valued floats; these
helpers require portable integer inputs and do not solve that language-level gap.

## Competitive research: Plum and voxel tooling

This is a feature and design comparison, not a benchmark or parity claim.

- [Marcel Garus's Plum type-system article](https://marcelgarus.dev/plum-types)
  describes structural recursive types and a representation that compares
  type strings by traversing pairs of positions. This is the Plum referenced
  in `ir-pipeline.md`, not other projects that share the name. Magnolia's
  dynamic values and AST tooling are not an implementation of Plum's static
  recursive type equivalence. A useful next research task is a finite,
  cycle-aware equivalence corpus and error diagnostics before proposing any
  recursive type checker or optimizer assumption.
- [Voxellius/Voxel](https://github.com/Voxellius/Voxel) is the **Voxel
  programming language** named by the user: a VxC bytecode runtime and
  optimizing compiler, not a voxel-world engine. Magnolia has an experimental
  Voxel parser, AST conversion and partial runtime (`voxel.md`), not VxC
  execution or full language compatibility. Voxel's effect-aware dead-code
  elimination, compact code and reference tests are relevant to Magnolia's
  compiler and runtime; detailed gaps are in
  [the language review](language-competitive-review.md).
- Separately, [voxel-land](https://github.com/voxel/voxel-land) is a terrain-generation
  plugin, not an engine. It generates grass, dirt, stone and trees on the
  `missingChunk` event, and can be unregistered. Magnolia's `voxel-parse` is
  a language frontend, not that terrain plugin; naming alone is not feature
  equivalence. Magnolia's scoped `app.once` event helper now has tested
  cancellation and reentrancy behavior; a future terrain service still needs
  a seeded chunk-generation contract, coordinate/size bounds, chunk lifecycle,
  persistence and rendering tests before any comparison.
- [Luanti](https://www.luanti.org/en/) is a broader voxel game platform whose
  site describes map generators, multiplayer, Lua modding and content
  distribution. Magnolia's component libraries and this roadmap do not yet
  establish equivalent integrated gameplay, multiplayer or content ecosystems.
  Qualify a small reproducible voxel vertical slice before measuring against it.
